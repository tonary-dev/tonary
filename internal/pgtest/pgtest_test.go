package pgtest_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/tonary-dev/tonary/internal/pgtest"
)

const childCase = "TONARY_PGTEST_CASE"

func TestMain(m *testing.M) {
	if os.Getenv(childCase) == "no-main" {
		os.Exit(m.Run())
	}
	pgtest.Main(m)
}

func TestIsolation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	first := connect(t, pgtest.New(t))
	var listenAddresses string
	if err := first.QueryRow(ctx, "SHOW listen_addresses").Scan(&listenAddresses); err != nil {
		t.Fatal(err)
	}
	if listenAddresses != "" {
		t.Fatalf("listen_addresses = %q, want empty", listenAddresses)
	}
	createTable(t, first, 1)

	t.Run("independent database", func(t *testing.T) {
		second := connect(t, pgtest.New(t))
		var tables int
		err := second.QueryRow(t.Context(), "SELECT count(*) FROM pg_catalog.pg_tables WHERE schemaname = 'public'").Scan(&tables)
		if err != nil {
			t.Fatal(err)
		}
		if tables != 0 {
			t.Fatalf("empty database has %d public tables", tables)
		}
		createTable(t, second, 2)
	})

	var values []int32
	if err := first.QueryRow(ctx, "SELECT array_agg(value ORDER BY value) FROM samples").Scan(&values); err != nil {
		t.Fatal(err)
	}
	if len(values) != 1 || values[0] != 1 {
		t.Fatalf("outer database contains %v, want [1]", values)
	}
}

func connect(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return conn
}

func createTable(t *testing.T, conn *pgx.Conn, value int) {
	t.Helper()
	if _, err := conn.Exec(t.Context(), "CREATE TABLE samples (value integer)"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), "INSERT INTO samples VALUES ($1)", value); err != nil {
		t.Fatal(err)
	}
}

func TestCleanup(t *testing.T) {
	t.Parallel()
	parent := connect(t, pgtest.New(t))
	for _, tc := range []struct {
		name string
		code int
	}{
		{"pass", 0},
		{"fail", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(childTempDir(t), "socket path")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			out, code := runChild(t, dir, "TestCleanupChild", tc.name,
				"PGHOST=/nonexistent", "PGPORT=1", "PGDATABASE=wrong", "PGUSER=wrong")
			if code != tc.code || tc.code != 0 && !strings.Contains(out, "intentional test failure") {
				t.Fatalf("child exited %d, want %d\n%s", code, tc.code, out)
			}
			_, report, found := strings.Cut(out, "postmaster PID ")
			line, _, _ := strings.Cut(report, "\n")
			pid, err := strconv.Atoi(line)
			if !found || err != nil || pid <= 0 {
				t.Fatalf("child did not report its postmaster PID\n%s", out)
			}
			if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
				t.Errorf("signal 0 to postmaster %d returned %v, want ESRCH", pid, err)
			}
			requireEmptyDir(t, dir)
			if err := parent.Ping(t.Context()); err != nil {
				t.Fatalf("parent database stopped responding: %v", err)
			}
		})
	}
}

func TestCleanupChild(t *testing.T) {
	mode := os.Getenv(childCase)
	if mode != "pass" && mode != "fail" {
		return
	}
	// Leave this session open so fast shutdown has to disconnect a client.
	conn, err := pgx.Connect(t.Context(), pgtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	var dataDir string
	if err := conn.QueryRow(t.Context(), "SHOW data_directory").Scan(&dataDir); err != nil {
		t.Fatal(err)
	}
	pidFile, err := os.ReadFile(filepath.Join(dataDir, "postmaster.pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, _, _ := strings.Cut(string(pidFile), "\n")
	fmt.Println("postmaster PID " + pid)
	if mode == "fail" {
		t.Fatal("intentional test failure")
	}
}

func TestStartupFailures(t *testing.T) {
	t.Parallel()
	t.Run("missing initdb", func(t *testing.T) {
		dir := childTempDir(t)
		out, code := runChild(t, dir, "TestStartupChild", "missing", "PATH="+t.TempDir())
		requireChildFailure(t, out, code, "find initdb in PATH", "executable file not found")
		for _, name := range []string{"first", "second"} {
			if !strings.Contains(out, "--- FAIL: TestStartupChild/"+name+" ") {
				t.Errorf("child test %s did not fail\n%s", name, out)
			}
		}
		if count := strings.Count(out, "find initdb in PATH"); count != 2 {
			t.Errorf("want initdb error from both tests, saw %d\n%s", count, out)
		}
		requireEmptyDir(t, dir)
	})
	t.Run("initdb output", func(t *testing.T) {
		dir := childTempDir(t)
		bin := t.TempDir()
		stub := "#!/bin/sh\necho 'stub initdb failed' >&2\nexit 1\n"
		if err := os.WriteFile(filepath.Join(bin, "initdb"), []byte(stub), 0700); err != nil {
			t.Fatal(err)
		}
		out, code := runChild(t, dir, "TestStartupChild", "initdb", "PATH="+bin+":"+os.Getenv("PATH"))
		requireChildFailure(t, out, code, "run initdb", "stub initdb failed")
		requireEmptyDir(t, dir)
	})
	t.Run("socket path too long", func(t *testing.T) {
		dir := filepath.Join(childTempDir(t), strings.Repeat("a", 108))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		out, code := runChild(t, dir, "TestStartupChild", "long-path")
		requireChildFailure(t, out, code, "postgres exited before accepting connections", "Unix-domain socket path", "is too long")
		requireEmptyDir(t, dir)
	})
	t.Run("socket path with a host separator", func(t *testing.T) {
		dir := filepath.Join(childTempDir(t), "socket,path")
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		out, code := runChild(t, dir, "TestStartupChild", "comma-path")
		requireChildFailure(t, out, code, "PostgreSQL test directory cannot contain a comma")
		requireEmptyDir(t, dir)
	})
	t.Run("missing TestMain integration", func(t *testing.T) {
		dir := childTempDir(t)
		out, code := runChild(t, dir, "TestStartupChild", "no-main")
		requireChildFailure(t, out, code, "pgtest.New requires pgtest.Main in TestMain")
		requireEmptyDir(t, dir)
	})
}

func TestStartupChild(t *testing.T) {
	switch os.Getenv(childCase) {
	case "missing":
		for _, name := range []string{"first", "second"} {
			t.Run(name, func(t *testing.T) {
				pgtest.New(t)
				t.Fatal("expected New to fail")
			})
		}
	case "initdb", "long-path", "comma-path", "no-main":
		pgtest.New(t)
		t.Fatal("expected New to fail")
	}
}

func childTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "pgc-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

func runChild(t *testing.T, dir, test, scenario string, env ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^"+test+"$", "-test.v")
	cmd.Env = append(os.Environ(), "TMPDIR="+dir, childCase+"="+scenario)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	var exit *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &exit) {
		t.Fatalf("run child test: %v\n%s", err, out)
	}
	return string(out), exit.ExitCode()
}

func requireChildFailure(t *testing.T, out string, code int, messages ...string) {
	t.Helper()
	if code != 1 || !strings.Contains(out, "--- FAIL: TestStartupChild ") || strings.Contains(out, "--- SKIP") {
		t.Fatalf("expected a failing child test, exit code %d\n%s", code, out)
	}
	for _, message := range messages {
		if !strings.Contains(out, message) {
			t.Errorf("expected child output to contain %q\n%s", message, out)
		}
	}
}

func requireEmptyDir(t *testing.T, dir string) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Errorf("child left files in %s: %v", dir, files)
	}
}
