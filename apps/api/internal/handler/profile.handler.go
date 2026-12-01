package handler

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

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

// UpdateName godoc
// @Summary      Change display name
// @Tags         profile
// @Accept       json
// @Produce      json
// @Param        body  body      requestForm.UpdateProfileRequest  true  "new name"
// @Success      200   {object}  response.Envelope{data=responseForm.UserResponse}
// @Failure      400   {object}  response.Envelope  "DISPLAY_NAME_LENGTH"
// @Router       /api/profile [patch]
func (h *ProfileHandler) UpdateName(c *gin.Context) {
	var req requestForm.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.UpdateDisplayName(c.Request.Context(), p.UserID, req.DisplayName)
	h.respondUser(c, user, err, "บันทึกแล้ว")
}

// UploadAvatar godoc
// @Summary      Upload profile picture
// @Description  multipart field "file". JPG/PNG/WebP up to 2 MB (type checked from content). Cropped to a square ≤256px; EXIF removed. 10 uploads per hour.
// @Tags         profile
// @Accept       multipart/form-data
// @Produce      json
// @Param        file  formData  file  true  "image"
// @Success      200   {object}  response.Envelope{data=responseForm.UserResponse}
// @Failure      400   {object}  response.Envelope  "AVATAR_TYPE / AVATAR_TOO_LARGE"
// @Failure      429   {object}  response.Envelope  "AVATAR_RATE_LIMIT"
// @Router       /api/profile/avatar [put]
func (h *ProfileHandler) UploadAvatar(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, utils.MaxAvatarBytes+multipartOverhead)
	fh, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			response.Error(c, usecase.ErrAvatarTooLarge)
			return
		}
		response.Error(c, errBadJSON)
		return
	}
	f, err := fh.Open()
	if err != nil {
		response.Error(c, errBadJSON)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, utils.MaxAvatarBytes+1))
	if err != nil {
		response.Error(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.SetAvatar(c.Request.Context(), p.UserID, data)
	h.respondUser(c, user, err, "อัปโหลดรูปแล้ว")
}

// RemoveAvatar godoc
// @Summary      Remove profile picture
// @Tags         profile
// @Produce      json
// @Success      200  {object}  response.Envelope{data=responseForm.UserResponse}
// @Router       /api/profile/avatar [delete]
func (h *ProfileHandler) RemoveAvatar(c *gin.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	user, err := h.uc.RemoveAvatar(c.Request.Context(), p.UserID)
	h.respondUser(c, user, err, "ลบรูปแล้ว")
}

func (h *ProfileHandler) respondUser(c *gin.Context, user *models.User, err error, msg string) {
	if err != nil {
		response.Error(c, err)
		return
	}
	res, err := UserResponseOf(c.Request.Context(), h.uc, user)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, msg, res)
}

// UserResponseOf maps a user to its public shape, with a short-lived avatar URL.
func UserResponseOf(ctx context.Context, profile usecase.ProfileUsecase, u *models.User) (responseForm.UserResponse, error) {
	url, err := profile.AvatarURL(ctx, u)
	if err != nil {
		return responseForm.UserResponse{}, err
	}
	return responseForm.UserResponse{ID: u.PublicID, Email: u.Email, DisplayName: u.DisplayName, AvatarURL: url}, nil
}
