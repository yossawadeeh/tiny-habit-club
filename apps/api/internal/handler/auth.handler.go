package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

var errBadJSON = apperror.BadRequest("INVALID_BODY", "ข้อมูลที่ส่งมาไม่ถูกต้อง")

// AuthHandler serves sign-up, login and the current user.
type AuthHandler struct {
	uc  usecase.AuthUsecase
	cfg *config.Config
}

// NewAuthHandler returns the AuthHandler.
func NewAuthHandler(uc usecase.AuthUsecase, cfg *config.Config) *AuthHandler {
	return &AuthHandler{uc: uc, cfg: cfg}
}

// Register godoc
// @Summary      Sign up
// @Description  Creates an account and signs in (sets auth cookies). US-1.1
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      requestForm.RegisterRequest  true  "sign-up data"
// @Success      201   {object}  response.Envelope{data=responseForm.UserResponse}
// @Failure      400   {object}  response.Envelope
// @Failure      409   {object}  response.Envelope  "EMAIL_TAKEN"
// @Router       /api/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req requestForm.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	res, err := h.uc.Register(c.Request.Context(), usecase.RegisterInput{
		Email: req.Email, Password: req.Password, PasswordConfirm: req.PasswordConfirm,
		DisplayName: req.DisplayName, UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	h.setAuthCookies(c, res)
	response.Success(c, http.StatusCreated, "", ToUserResponse(res.User))
}

// Login godoc
// @Summary      Log in
// @Description  Signs in with email + password (sets auth cookies). 5 failures in 15 minutes lock the email for 15 minutes. US-1.2
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      requestForm.LoginRequest  true  "credentials"
// @Success      200   {object}  response.Envelope{data=responseForm.UserResponse}
// @Failure      401   {object}  response.Envelope  "INVALID_CREDENTIALS"
// @Failure      429   {object}  response.Envelope  "LOGIN_LOCKED"
// @Router       /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req requestForm.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	res, err := h.uc.Login(c.Request.Context(), usecase.LoginInput{
		Email: req.Email, Password: req.Password, UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	h.setAuthCookies(c, res)
	response.Success(c, http.StatusOK, "", ToUserResponse(res.User))
}

// Me godoc
// @Summary      Current user
// @Tags         auth
// @Produce      json
// @Success      200  {object}  response.Envelope{data=responseForm.UserResponse}
// @Failure      401  {object}  response.Envelope  "UNAUTHENTICATED"
// @Router       /api/auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.Me(c.Request.Context(), p.UserID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "", ToUserResponse(user))
}

// Refresh godoc
// @Summary      Refresh access token
// @Description  Uses the refresh cookie to issue a new access cookie and extends the 7-day idle window. US-1.2 AC3
// @Tags         auth
// @Produce      json
// @Success      200  {object}  response.Envelope{data=responseForm.UserResponse}
// @Failure      401  {object}  response.Envelope  "UNAUTHENTICATED (cookies cleared)"
// @Router       /api/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	refresh, _ := c.Cookie(constants.RefreshCookie)
	res, err := h.uc.Refresh(c.Request.Context(), refresh)
	if err != nil {
		h.clearAuthCookies(c)
		response.Error(c, err)
		return
	}
	h.setAuthCookies(c, res)
	response.Success(c, http.StatusOK, "", ToUserResponse(res.User))
}

// Logout godoc
// @Summary      Log out this device
// @Description  Revokes the current session (API and real-time stop working right away) and clears cookies. Idempotent. US-1.2 AC4
// @Tags         auth
// @Produce      json
// @Success      200  {object}  response.Envelope
// @Router       /api/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	access, _ := c.Cookie(constants.AccessCookie)
	refresh, _ := c.Cookie(constants.RefreshCookie)
	err := h.uc.Logout(c.Request.Context(), access, refresh)
	h.clearAuthCookies(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "ออกจากระบบแล้ว", nil)
}

// ChangePassword godoc
// @Summary      Change password
// @Description  Requires the current password. Signs out all other devices; this one stays signed in. US-1.3
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      requestForm.ChangePasswordRequest  true  "passwords"
// @Success      200   {object}  response.Envelope
// @Failure      400   {object}  response.Envelope  "CURRENT_PASSWORD_WRONG / PASSWORD_LENGTH / PASSWORD_MISMATCH"
// @Failure      401   {object}  response.Envelope
// @Router       /api/auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req requestForm.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	err := h.uc.ChangePassword(c.Request.Context(), usecase.ChangePasswordInput{
		UserID: p.UserID, SessionID: p.SessionID,
		CurrentPassword: req.CurrentPassword, NewPassword: req.NewPassword, NewPasswordConfirm: req.NewPasswordConfirm,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "เปลี่ยนรหัสผ่านแล้ว", nil)
}

// clearAuthCookies expires both auth cookies.
func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(constants.AccessCookie, "", -1, "/", "", h.cfg.CookieSecure, true)
	c.SetCookie(constants.RefreshCookie, "", -1, constants.RefreshCookiePath, "", h.cfg.CookieSecure, true)
}

// setAuthCookies sets httpOnly, SameSite=Lax cookies. Tokens never reach JS
// (frontend-module fetching-decision: Vite SPA → backend-set httpOnly cookie).
func (h *AuthHandler) setAuthCookies(c *gin.Context, res *usecase.AuthResult) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(constants.AccessCookie, res.AccessToken, int(constants.SessionIdleTTL.Seconds()), "/", "", h.cfg.CookieSecure, true)
	c.SetCookie(constants.RefreshCookie, res.RefreshToken, int(constants.SessionIdleTTL.Seconds()), constants.RefreshCookiePath, "", h.cfg.CookieSecure, true)
}

// ToUserResponse maps a user to its public shape.
func ToUserResponse(u *models.User) responseForm.UserResponse {
	return responseForm.UserResponse{ID: u.PublicID, Email: u.Email, DisplayName: u.DisplayName}
}
