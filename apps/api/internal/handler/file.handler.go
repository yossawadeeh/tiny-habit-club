package handler

import (
	"errors"
	"io"
	"net/http"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
	"tiny-habit-club/api/shared/utils"
)

// FileHandler serves uploads (ADR 0004).
type FileHandler struct{ uc usecase.FileUsecase }

// NewFileHandler returns the FileHandler.
func NewFileHandler(uc usecase.FileUsecase) *FileHandler { return &FileHandler{uc: uc} }

func (h *FileHandler) Upload(c *engine.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, utils.MaxCheckInPhotoBytes+multipartOverhead)
	fh, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			response.Fail(c, usecase.ErrPhotoTooLarge)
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
	data, err := io.ReadAll(io.LimitReader(f, utils.MaxCheckInPhotoBytes+1))
	if err != nil {
		response.Fail(c, errBadJSON)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	file, err := h.uc.Upload(c.Request.Context(), p.UserID, c.PostForm("purpose"), data)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, responseForm.FileResponse{
		ID: file.PublicID, ContentType: file.ContentType, SizeBytes: file.SizeBytes, Width: file.Width, Height: file.Height,
	})
}
