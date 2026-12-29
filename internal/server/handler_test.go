package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	tonaryv1 "github.com/tonary-dev/tonary/internal/gen/tonary/v1"
	"github.com/tonary-dev/tonary/internal/gen/tonary/v1/tonaryv1connect"
	"github.com/tonary-dev/tonary/internal/identity"
)

const sessionCookie = "session=known-to-test"

func testSession(r *http.Request) identity.Principal {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value != "known-to-test" {
		return identity.Principal{}
	}
	return identity.Principal{UserID: "test-user", Role: identity.Listener}
}

func TestServerInfoRequiresVerifiedPrincipal(t *testing.T) {
	tests := []struct {
		name    string
		resolve identity.Resolver
		cookie  string
	}{
		{name: "absent resolver", cookie: sessionCookie},
		{name: "absent session", resolve: testSession},
		{name: "unknown session", resolve: testSession, cookie: "session=unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := httptest.NewTestServer(t, NewHandler("v1.2.3-test", http.NotFoundHandler(), tt.resolve))
			transport := app.Client()
			transport.CheckRedirect = func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			}

			for _, protocol := range []struct {
				name string
				opts []connect.ClientOption
			}{
				{name: "Connect"},
				{name: "gRPC-Web", opts: []connect.ClientOption{connect.WithGRPCWeb()}},
			} {
				t.Run(protocol.name, func(t *testing.T) {
					client := tonaryv1connect.NewServerServiceClient(transport, app.URL, protocol.opts...)
					request := connect.NewRequest(&tonaryv1.GetServerInfoRequest{})
					request.Header().Set("Cookie", tt.cookie)
					request.Header().Set("X-Forwarded-User", "test-user")
					request.Header().Set("X-Forwarded-Role", "administrator")

					if _, err := client.GetServerInfo(t.Context(), request); connect.CodeOf(err) != connect.CodeUnauthenticated {
						t.Errorf("GetServerInfo error = %v, want unauthenticated", err)
					}
				})
			}
		})
	}
}

func TestServerInfoAcceptsVerifiedSession(t *testing.T) {
	const version = "v1.2.3-test"

	app := httptest.NewTestServer(t, NewHandler(version, http.NotFoundHandler(), testSession))
	client := tonaryv1connect.NewServerServiceClient(app.Client(), app.URL)
	request := connect.NewRequest(&tonaryv1.GetServerInfoRequest{})
	request.Header().Set("Cookie", sessionCookie)

	response, err := client.GetServerInfo(t.Context(), request)
	if err != nil {
		t.Fatalf("GetServerInfo: %v", err)
	}
	if got := response.Msg.GetVersion(); got != version {
		t.Errorf("version = %q, want %q", got, version)
	}
}

func TestProductRoutesRequireVerifiedPrincipal(t *testing.T) {
	app := NewHandler("v1.2.3-test", http.NotFoundHandler(), testSession)
	operation := func(w http.ResponseWriter, r *http.Request) {
		principal, ok := identity.FromContext(r.Context())
		if !ok {
			t.Error("product operation reached without a principal")
			http.Error(w, "missing principal", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "%s:%s", principal.UserID, principal.Role)
	}

	// Register siblings just as a new operation would, without a local auth check.
	app.product.HandleFunc("GET /test-operation", operation)
	app.product.HandleFunc("GET /media/test-asset", operation)
	app.product.HandleFunc("GET /artwork/test-release", operation)

	for _, target := range []string{"/test-operation", "/media/test-asset", "/artwork/test-release"} {
		t.Run(target, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, target, nil)
			request.Header.Set("Range", "bytes=0-3")
			request.Header.Set("X-Forwarded-User", "other-user")
			request.Header.Set("X-Forwarded-Role", "administrator")

			anonymous := httptest.NewRecorder()
			app.ServeHTTP(anonymous, request)
			if anonymous.Code != http.StatusUnauthorized || anonymous.Header().Get("Location") != "" {
				t.Errorf("anonymous status = %d, Location = %q, want 401 without redirect",
					anonymous.Code, anonymous.Header().Get("Location"))
			}

			request.Header.Set("Cookie", sessionCookie)
			signedIn := httptest.NewRecorder()
			app.ServeHTTP(signedIn, request)
			if signedIn.Code != http.StatusOK || signedIn.Body.String() != "test-user:listener" {
				t.Errorf("signed-in status = %d, body = %q, want 200 and verified listener",
					signedIn.Code, signedIn.Body.String())
			}
		})
	}
}

func TestUnknownProductRoutesStayOutOfWebFallback(t *testing.T) {
	web := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "web app")
	})
	app := NewHandler("v1.2.3-test", web, testSession)

	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK || response.Body.String() != "web app" {
		t.Errorf("web status = %d, body = %q, want 200 and web app", response.Code, response.Body.String())
	}

	for _, target := range []string{"/tonary.v1.MissingService/Read", "/api/missing", "/media/missing", "/artwork/missing"} {
		t.Run(target, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, target, nil)
			request.Header.Set("Cookie", sessionCookie)
			response := httptest.NewRecorder()

			app.ServeHTTP(response, request)
			if response.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", response.Code)
			}
		})
	}
}
