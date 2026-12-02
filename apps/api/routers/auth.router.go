package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterAuthRoutes mounts /api/auth.
func RegisterAuthRoutes(r *engine.Engine, h *handler.AuthHandler, requireAuth middlewares.RequireAuth) {
	auth := engine.HandlerFunc(requireAuth)
	g := r.Group("/api/auth")
	g.POST("/register", h.Register).Doc(tag("auth"), sum("Sign up"),
		desc("Creates an account and signs in (sets httpOnly auth cookies). US-1.1"),
		body[requestForm.RegisterRequest](), item[responseForm.UserResponse](http.StatusCreated),
		errOf(http.StatusBadRequest), errOf(http.StatusConflict))
	g.POST("/login", h.Login).Doc(tag("auth"), sum("Log in"),
		desc("Email + password. 5 failures in 15 minutes lock the email for 15 minutes (LOGIN_LOCKED). US-1.2"),
		body[requestForm.LoginRequest](), item[responseForm.UserResponse](http.StatusOK),
		errOf(http.StatusUnauthorized), errOf(http.StatusTooManyRequests))
	g.POST("/refresh", h.Refresh).Doc(tag("auth"), sum("Refresh access token"),
		desc("Uses the refresh cookie; extends the 7-day idle window. 401 clears cookies. US-1.2 AC3"),
		item[responseForm.UserResponse](http.StatusOK), errOf(http.StatusUnauthorized))
	g.POST("/logout", h.Logout).Doc(tag("auth"), sum("Log out this device"),
		desc("Revokes the session (API and real-time stop at once) and clears cookies. Idempotent. US-1.2 AC4"),
		item[struct{}](http.StatusOK))
	g.GET("/me", auth, h.Me).Doc(tag("auth"), sum("Current user"),
		item[responseForm.UserResponse](http.StatusOK), errOf(http.StatusUnauthorized))
	g.PUT("/password", auth, h.ChangePassword).Doc(tag("auth"), sum("Change password"),
		desc("Requires the current password. Signs out all other devices. US-1.3"),
		body[requestForm.ChangePasswordRequest](), item[struct{}](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusUnauthorized))
}
