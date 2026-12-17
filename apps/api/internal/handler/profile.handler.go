package handler

import (
	"context"
	"errors"
	"io"
	"net/http"

	"tiny-habit-club/api/internal/engine"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
	"tiny-habit-club/api/shared/utils"
)

// multipartOverhead allows for form boundaries/headers on top of the file itself.
const multipartOverhead = 64 << 10

// ProfileHandler serves the signed-in user's profile (F2).
type ProfileHandler struct{ uc usecase.ProfileUsecase }

// NewProfileHandler returns the ProfileHandler.
func NewProfileHandler(uc usecase.ProfileUsecase) *ProfileHandler {
	return &ProfileHandler{uc: uc}
}

func (h *ProfileHandler) UpdateName(c *engine.Context) {
	var req requestForm.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.UpdateDisplayName(c.Request.Context(), p.UserID, req.DisplayName)
	h.respondUser(c, user, err, "บันทึกแล้ว")
}

func (h *ProfileHandler) UploadAvatar(c *engine.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, utils.MaxAvatarBytes+multipartOverhead)
	fh, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			response.Fail(c, usecase.ErrAvatarTooLarge)
			return
		}
		response.Fail(c, errBadJSON)
		return
	}
	f, err := fh.Open()
	if err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, utils.MaxAvatarBytes+1))
	if err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.SetAvatar(c.Request.Context(), p.UserID, data)
	h.respondUser(c, user, err, "อัปโหลดรูปแล้ว")
}

func (h *ProfileHandler) RemoveAvatar(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.RemoveAvatar(c.Request.Context(), p.UserID)
	h.respondUser(c, user, err, "ลบรูปแล้ว")
}

func (h *ProfileHandler) respondUser(c *engine.Context, user *models.User, err error, msg string) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	res, err := UserResponseOf(c.Request.Context(), h.uc, user)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// UserResponseOf maps a user to its public shape, with a short-lived avatar URL.
func UserResponseOf(ctx context.Context, profile usecase.ProfileUsecase, u *models.User) (responseForm.UserResponse, error) {
	url, err := profile.AvatarURL(ctx, u)
	if err != nil {
		return responseForm.UserResponse{}, err
	}
	return responseForm.UserResponse{ID: u.PublicID, Email: u.Email, DisplayName: u.DisplayName, AvatarURL: url,
		MustChangePassword: u.MustChangePassword}, nil
}
