// Package serverinfo serves tonary.v1.ServerService, which describes the running server.
package serverinfo

import (
	"context"
	"net/http"

	"connectrpc.com/connect"

	tonaryv1 "github.com/tonary-dev/tonary/internal/gen/tonary/v1"
	"github.com/tonary-dev/tonary/internal/gen/tonary/v1/tonaryv1connect"
)

// NewHandler returns the service's Connect handler and the path prefix to mount it on.
func NewHandler(version string) (string, http.Handler) {
	return tonaryv1connect.NewServerServiceHandler(service{version: version})
}

type service struct {
	version string
}

func (s service) GetServerInfo(
	context.Context,
	*connect.Request[tonaryv1.GetServerInfoRequest],
) (*connect.Response[tonaryv1.GetServerInfoResponse], error) {
	return connect.NewResponse(&tonaryv1.GetServerInfoResponse{Version: s.version}), nil
}
