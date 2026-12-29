// Package pgtest provides empty databases on a private PostgreSQL instance for tests.
package pgtest

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	port            = "5432"
	startupTimeout  = 60 * time.Second
	shutdownTimeout = 10 * time.Second
)

var (
	mainRunning atomic.Bool
	startOnce   sync.Once
	server      *instance
	startErr    error
)

// Main runs the tests and cleans up their PostgreSQL instance. Call it from TestMain.
func Main(m *testing.M) {
	mainRunning.Store(true)
	code := m.Run()
	mainRunning.Store(false)
	if server != nil {
		if err := server.cleanup(nil); err != nil {
			fmt.Fprintln(os.Stderr, err)
			code = 1
		}
	}
	os.Exit(code)
}

// New creates an empty database for tb and returns its connection URL.
// The database lives until the test binary finishes running its tests.
func New(tb testing.TB) string {
	tb.Helper()
	if !mainRunning.Load() {
		tb.Fatal("pgtest.New requires pgtest.Main in TestMain")
	}
	startOnce.Do(func() {
		server, startErr = start()
	})
	if startErr != nil {
		tb.Fatal(startErr)
	}

	ctx := tb.Context()
	conn, err := pgx.Connect(ctx, server.databaseURL("postgres"))
	if err != nil {
		tb.Fatalf("connect to postgres to create test database: %v", err)
	}
	defer conn.Close(ctx)

	name := fmt.Sprintf("test_%d", server.nextDatabase.Add(1))
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		tb.Fatalf("create PostgreSQL test database: %v", err)
	}
	return server.databaseURL(name)
}

type instance struct {
	dir          string
	process      *os.Process
	done         chan struct{}
	waitErr      error // Written before done is closed.
	nextDatabase atomic.Uint64
}

func (s *instance) databaseURL(database string) string {
	query := url.Values{
		"host":    {s.dir},
		"port":    {port},
		"sslmode": {"disable"},
	}
	// PostgreSQL URIs require percent escapes for spaces.
	rawQuery := strings.ReplaceAll(query.Encode(), "+", "%20")
	u := url.URL{
		Scheme:   "postgresql",
		User:     url.User("postgres"),
		Path:     "/" + database,
		RawQuery: rawQuery,
	}
	return u.String()
}

func start() (_ *instance, err error) {
	initdb, err := exec.LookPath("initdb")
	if err != nil {
		return nil, fmt.Errorf("find initdb in PATH: %w", err)
	}
	postgres, err := exec.LookPath("postgres")
	if err != nil {
		return nil, fmt.Errorf("find postgres in PATH: %w", err)
	}

	// Keep the Unix socket path short. MkdirTemp's 0700 mode protects trust authentication.
	dir, err := os.MkdirTemp("", "pg-")
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL test directory: %w", err)
	}
	s := &instance{dir: dir}
	defer func() {
		if err != nil {
			err = s.cleanup(err)
		}
	}()

	dir, err = filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve PostgreSQL test directory: %w", err)
	}
	s.dir = dir
	// pgx treats commas as host separators, including in a socket directory.
	if strings.Contains(dir, ",") {
		return nil, fmt.Errorf("PostgreSQL test directory cannot contain a comma: %q", dir)
	}

	log, err := os.Create(s.logPath())
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL test log: %w", err)
	}
	defer log.Close()

	data := filepath.Join(dir, "data")
	init := exec.Command(initdb, "-D", data, "--username=postgres", "--auth=trust", "--encoding=UTF8", "--no-locale")
	init.Stdout, init.Stderr = log, log
	if err := init.Run(); err != nil {
		return nil, fmt.Errorf("run initdb: %w", err)
	}
	cmd := exec.Command(postgres, "-D", data,
		"-c", "listen_addresses=",
		"-c", `unix_socket_directories="`+strings.ReplaceAll(dir, `"`, `""`)+`"`,
		"-c", "port="+port,
		"-c", "fsync=off",
		"-c", "synchronous_commit=off",
		"-c", "full_page_writes=off",
	)
	// A server left behind by a killed test binary must not hold go test's output pipes.
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start postgres: %w", err)
	}
	s.process = cmd.Process
	s.done = make(chan struct{})
	go func() {
		s.waitErr = cmd.Wait()
		close(s.done)
	}()
	if err := s.waitReady(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *instance) waitReady() error {
	ctx, cancel := context.WithTimeout(context.Background(), startupTimeout)
	defer cancel()
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	dsn := s.databaseURL("postgres")
	for {
		attempt, cancel := context.WithTimeout(ctx, time.Second)
		conn, err := pgx.Connect(attempt, dsn)
		if err == nil {
			conn.Close(attempt)
		}
		cancel()
		if err == nil {
			return nil
		}

		select {
		case <-s.done:
			return errors.New("postgres exited before accepting connections")
		case <-ctx.Done():
			return fmt.Errorf("wait for postgres readiness: %w", err)
		case <-ticker.C:
		}
	}
}

func (s *instance) logPath() string {
	return filepath.Join(s.dir, "postgres.log")
}

func (s *instance) cleanup(cause error) error {
	if err := s.stop(); err != nil {
		cause = errors.Join(cause, fmt.Errorf("stop postgres: %w", err))
	}
	output, _ := os.ReadFile(s.logPath())
	if err := os.RemoveAll(s.dir); err != nil {
		cause = errors.Join(cause, fmt.Errorf("remove PostgreSQL test directory: %w", err))
	}
	if cause != nil && len(output) > 0 {
		return fmt.Errorf("%w\nPostgreSQL output:\n%s", cause, output)
	}
	return cause
}

func (s *instance) stop() error {
	if s.process == nil {
		return nil
	}
	// SIGINT is fast shutdown and disconnects any clients left open by tests.
	if err := s.process.Signal(syscall.SIGINT); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return errors.Join(fmt.Errorf("signal fast shutdown: %w", err), s.kill())
	}

	timer := time.NewTimer(shutdownTimeout)
	defer timer.Stop()
	select {
	case <-s.done:
		return s.waitErr
	case <-timer.C:
		return errors.Join(fmt.Errorf("fast shutdown timed out after %s", shutdownTimeout), s.kill())
	}
}

func (s *instance) kill() error {
	if err := s.process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("kill postgres: %w", err)
	}
	<-s.done
	return nil
}
