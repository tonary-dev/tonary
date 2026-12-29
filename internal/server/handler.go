// Package server assembles Tonary's HTTP application.
package server

import (
	"errors"
	"net/http"
	"path"
	"strings"

	"connectrpc.com/connect"

	"github.com/tonary-dev/tonary/internal/identity"
	"github.com/tonary-dev/tonary/internal/serverinfo"
)

// Handler serves product routes and the web client.
type Handler struct {
	product  *http.ServeMux
	web      http.Handler
	resolve  identity.Resolver
	rpcError *connect.ErrorWriter
}

// NewHandler assembles the server with its web handler and session resolver.
// The resolver may be nil during bootstrap, when every product request is refused.
func NewHandler(version string, web http.Handler, resolve identity.Resolver) *Handler {
	product := http.NewServeMux()
	product.Handle(serverinfo.NewHandler(version))

	return &Handler{
		product:  product,
		web:      web,
		resolve:  resolve,
		rpcError: connect.NewErrorWriter(),
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestPath := path.Clean(r.URL.Path)
	rpc := strings.HasPrefix(requestPath, "/tonary.v1.")
	namespace, _, _ := strings.Cut(strings.TrimPrefix(requestPath, "/"), "/")
	_, pattern := h.product.Handler(r)

	// Unknown API and media paths stay out of the web fallback.
	if pattern == "" && !rpc && namespace != "api" && namespace != "media" && namespace != "artwork" {
		h.web.ServeHTTP(w, r)
		return
	}

	request, ok := h.resolve.Authenticate(r)
	if !ok {
		const message = "Sign in to Tonary to continue."
		if rpc {
			_ = h.rpcError.Write(w, r, connect.NewError(connect.CodeUnauthenticated, errors.New(message)))
		} else {
			http.Error(w, message, http.StatusUnauthorized)
		}
		return
	}

	// Dispatch through the mux so it populates path values for the operation.
	h.product.ServeHTTP(w, request)
}
