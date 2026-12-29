// Package identity establishes the principal for a request.
package identity

import (
	"context"
	"net/http"
)

// Role is the authority granted to a signed-in user.
type Role string

const (
	Administrator Role = "administrator"
	Listener      Role = "listener"
)

// Principal identifies the signed-in user and their role.
type Principal struct {
	UserID string
	Role   Role
}

// Resolver verifies a sign-in session and returns its principal, or a zero
// principal when the request has no valid session.
type Resolver func(*http.Request) Principal

type principalKey struct{}

// Authenticate attaches a verified principal to the request. A nil resolver
// leaves every request unauthenticated.
func (resolve Resolver) Authenticate(r *http.Request) (*http.Request, bool) {
	if resolve == nil {
		return nil, false
	}
	principal := resolve(r)
	if principal.UserID == "" || (principal.Role != Administrator && principal.Role != Listener) {
		return nil, false
	}

	ctx := context.WithValue(r.Context(), principalKey{}, principal)
	return r.WithContext(ctx), true
}

// FromContext returns the principal previously established for the request.
func FromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}
