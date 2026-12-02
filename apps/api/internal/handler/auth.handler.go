package handler

import (
	"net/http"

	"tiny-habit-club/api/internal/engine"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/domain/requestForm"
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
	uc      usecase.AuthUsecase
	profile usecase.ProfileUsecase
	cfg     *config.Config
}

// NewAuthHandler returns the AuthHandler.
func NewAuthHandler(uc usecase.AuthUsecase, profile usecase.ProfileUsecase, cfg *config.Config) *AuthHandler {
	return &AuthHandler{uc: uc, profile: profile, cfg: cfg}
}

func (h *AuthHandler) Register(c *engine.Context) {
	var req requestForm.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	res, err := h.uc.Register(c.Request.Context(), usecase.RegisterInput{
		Email: req.Email, Password: req.Password, PasswordConfirm: req.PasswordConfirm,
		DisplayName: req.DisplayName, UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.setAuthCookies(c, res)
	h.respondUser(c, http.StatusCreated, res.User)
}

func (h *AuthHandler) Login(c *engine.Context) {
	var req requestForm.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	res, err := h.uc.Login(c.Request.Context(), usecase.LoginInput{
		Email: req.Email, Password: req.Password, UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.setAuthCookies(c, res)
	h.respondUser(c, http.StatusOK, res.User)
}

func (h *AuthHandler) Me(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.Me(c.Request.Context(), p.UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.respondUser(c, http.StatusOK, user)
}

func (h *AuthHandler) Refresh(c *engine.Context) {
	refresh, _ := c.Cookie(constants.RefreshCookie)
	res, err := h.uc.Refresh(c.Request.Context(), refresh)
	if err != nil {
		h.clearAuthCookies(c)
		response.Fail(c, err)
		return
	}
	h.setAuthCookies(c, res)
	h.respondUser(c, http.StatusOK, res.User)
}

func (h *AuthHandler) Logout(c *engine.Context) {
	access, _ := c.Cookie(constants.AccessCookie)
	refresh, _ := c.Cookie(constants.RefreshCookie)
	err := h.uc.Logout(c.Request.Context(), access, refresh)
	h.clearAuthCookies(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *AuthHandler) ChangePassword(c *engine.Context) {
	var req requestForm.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	err := h.uc.ChangePassword(c.Request.Context(), usecase.ChangePasswordInput{
		UserID: p.UserID, SessionID: p.SessionID,
		CurrentPassword: req.CurrentPassword, NewPassword: req.NewPassword, NewPasswordConfirm: req.NewPasswordConfirm,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, nil)
}

// clearAuthCookies expires both auth cookies.
func (h *AuthHandler) clearAuthCookies(c *engine.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(constants.AccessCookie, "", -1, "/", "", h.cfg.CookieSecure, true)
	c.SetCookie(constants.RefreshCookie, "", -1, constants.RefreshCookiePath, "", h.cfg.CookieSecure, true)
}

// setAuthCookies sets httpOnly, SameSite=Lax cookies. Tokens never reach JS
// (frontend-module fetching-decision: Vite SPA → backend-set httpOnly cookie).
func (h *AuthHandler) setAuthCookies(c *engine.Context, res *usecase.AuthResult) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(constants.AccessCookie, res.AccessToken, int(constants.SessionIdleTTL.Seconds()), "/", "", h.cfg.CookieSecure, true)
	c.SetCookie(constants.RefreshCookie, res.RefreshToken, int(constants.SessionIdleTTL.Seconds()), constants.RefreshCookiePath, "", h.cfg.CookieSecure, true)
}

func (h *AuthHandler) respondUser(c *engine.Context, status int, u *models.User) {
	res, err := UserResponseOf(c.Request.Context(), h.profile, u)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if status == http.StatusCreated {
		response.Created(c, res)
		return
	}
	response.OK(c, res)
}
