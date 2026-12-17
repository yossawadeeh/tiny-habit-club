// Package middlewares holds request middleware shared by all features.
package middlewares

import (
	"context"

	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/response"
	"tiny-habit-club/api/shared/utils"
)

const principalKey = "thc.principal"

// Authenticator validates an access token and its session. Implemented by the
// auth usecase.
type Authenticator interface {
	Authenticate(ctx context.Context, accessToken string) (utils.Principal, error)
}

// RequireAuth rejects requests without a valid session.
//
// Not engine/plugin-jwt's Middleware: that reads "Authorization: Bearer" and
// trusts the JWT alone. Here the token comes from the httpOnly cookie
// (frontend-module) and the session row is checked on every request so
// logout/password change apply at once (ADR 0003).
type RequireAuth engine.HandlerFunc

// NewRequireAuth builds the middleware.
func NewRequireAuth(auth Authenticator) RequireAuth {
	return func(c *engine.Context) {
		token, _ := c.Cookie(constants.AccessCookie)
		p, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			response.Fail(c, err)
			return
		}
		if p.MustChangePassword && !allowedBeforePasswordChange[c.FullPath()] {
			response.Fail(c, ErrPasswordChangeRequired)
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

// ErrPasswordChangeRequired: the user logged in with an admin's temporary
// password and must set a new one first (US-12.1 AC4).
var ErrPasswordChangeRequired = apperror.Forbidden("PASSWORD_CHANGE_REQUIRED",
	"กรุณาตั้งรหัสผ่านใหม่ก่อนใช้งานต่อ")

// allowedBeforePasswordChange are the routes behind RequireAuth that a user
// with a temporary password may call (logout needs no RequireAuth).
var allowedBeforePasswordChange = map[string]bool{
	"/api/auth/me":       true,
	"/api/auth/password": true,
}

// OptionalAuth sets the caller when a valid session is present and lets the
// request through either way (pages guests can also see).
type OptionalAuth engine.HandlerFunc

// NewOptionalAuth builds the middleware.
func NewOptionalAuth(auth Authenticator) OptionalAuth {
	return func(c *engine.Context) {
		if token, err := c.Cookie(constants.AccessCookie); err == nil && token != "" {
			if p, err := auth.Authenticate(c.Request.Context(), token); err == nil {
				c.Set(principalKey, p)
			}
		}
		c.Next()
	}
}

// PrincipalFrom returns the caller set by RequireAuth / OptionalAuth.
func PrincipalFrom(c *engine.Context) (utils.Principal, bool) {
	v, ok := c.Get(principalKey)
	if !ok {
		return utils.Principal{}, false
	}
	p, ok := v.(utils.Principal)
	return p, ok
}
