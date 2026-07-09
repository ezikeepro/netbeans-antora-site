// Package middleware provides authentication and role-based access control for
// the HTTP API.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

type ctxKey string

const principalKey ctxKey = "principal"

// Principal is the authenticated identity attached to a request context.
type Principal struct {
	UserID uuid.UUID
	Role   models.Role
}

// FromContext returns the authenticated principal, if any.
func FromContext(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(principalKey).(*Principal)
	return p, ok
}

// MustPrincipal returns the principal, assuming Authenticator ran first.
func MustPrincipal(ctx context.Context) *Principal {
	p, _ := FromContext(ctx)
	return p
}

// Authenticator validates the access token from the Authorization header (or the
// access_token cookie) and attaches the principal to the request context.
func Authenticator(jwtm *auth.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				if c, err := r.Cookie("access_token"); err == nil {
					token = c.Value
				}
			}
			if token == "" {
				httpx.Error(w, http.StatusUnauthorized, "missing access token")
				return
			}
			claims, err := jwtm.Parse(token)
			if err != nil || claims.Type != auth.AccessToken {
				httpx.Error(w, http.StatusUnauthorized, "invalid access token")
				return
			}
			ctx := context.WithValue(r.Context(), principalKey,
				&Principal{UserID: claims.UserID, Role: claims.Role})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole restricts a route to one or more roles.
func RequireRole(roles ...models.Role) func(http.Handler) http.Handler {
	allowed := make(map[models.Role]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := FromContext(r.Context())
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated")
				return
			}
			if _, ok := allowed[p.Role]; !ok {
				httpx.Error(w, http.StatusForbidden, "insufficient role")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}
