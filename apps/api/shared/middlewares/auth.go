// Package middlewares holds gin middleware shared by all features.
package middlewares

import (
	"context"

	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/shared/constants"
	"tiny-habit-club/api/shared/response"
	"tiny-habit-club/api/shared/utils"
)

const principalKey = "thc.principal"

// Authenticator validates an access token. Implemented by the auth usecase.
type Authenticator interface {
	Authenticate(ctx context.Context, accessToken string) (utils.Principal, error)
}

// RequireAuth is the middleware that rejects requests without a valid session.
type RequireAuth gin.HandlerFunc

// NewRequireAuth builds the middleware. Every protected route group uses it, so
// the server checks the session on every request (PRD 7 Security).
func NewRequireAuth(auth Authenticator) RequireAuth {
	return func(c *gin.Context) {
		token, _ := c.Cookie(constants.AccessCookie)
		p, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			response.Error(c, err)
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

// OptionalAuth sets the caller when a valid session is present, and lets the
// request through either way (pages that guests can also see).
type OptionalAuth gin.HandlerFunc

// NewOptionalAuth builds the middleware.
func NewOptionalAuth(auth Authenticator) OptionalAuth {
	return func(c *gin.Context) {
		if token, err := c.Cookie(constants.AccessCookie); err == nil && token != "" {
			if p, err := auth.Authenticate(c.Request.Context(), token); err == nil {
				c.Set(principalKey, p)
			}
		}
		c.Next()
	}
}

// PrincipalFrom returns the caller set by RequireAuth.
func PrincipalFrom(c *gin.Context) (utils.Principal, bool) {
	v, ok := c.Get(principalKey)
	if !ok {
		return utils.Principal{}, false
	}
	p, ok := v.(utils.Principal)
	return p, ok
}
