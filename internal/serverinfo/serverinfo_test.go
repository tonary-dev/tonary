package serverinfo_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	tonaryv1 "github.com/tonary-dev/tonary/internal/gen/tonary/v1"
	"github.com/tonary-dev/tonary/internal/gen/tonary/v1/tonaryv1connect"
	"github.com/tonary-dev/tonary/internal/serverinfo"
)

func TestGetServerInfoReportsVersion(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle(serverinfo.NewHandler("v1.2.3-test"))
	// In memory: the check runs where even loopback may be down.
	server := httptest.NewTestServer(t, mux)
	client := tonaryv1connect.NewServerServiceClient(server.Client(), server.URL)

	response, err := client.GetServerInfo(t.Context(), connect.NewRequest(&tonaryv1.GetServerInfoRequest{}))
	if err != nil {
		t.Fatalf("GetServerInfo: %v", err)
	}

	if got := response.Msg.GetVersion(); got != "v1.2.3-test" {
		t.Errorf("version = %q, want %q", got, "v1.2.3-test")
	}
}
