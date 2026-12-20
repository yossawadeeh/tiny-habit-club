package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// avatarUpload documents the multipart upload.
type avatarUpload struct {
	File string `formData:"file" format:"binary" required:"true" description:"JPG/PNG/WebP up to 10 MB"`
}

// RegisterProfileRoutes mounts /api/profile (signed-in only).
func RegisterProfileRoutes(r *engine.Engine, h *handler.ProfileHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/profile", engine.HandlerFunc(requireAuth))
	g.PATCH("", h.UpdateName).Doc(tag("profile"), sum("Change display name"),
		body[requestForm.UpdateProfileRequest](), item[responseForm.UserResponse](http.StatusOK), errOf(http.StatusBadRequest))
	g.PUT("/avatar", h.UploadAvatar).Doc(tag("profile"), sum("Upload profile picture"),
		desc("Type checked from content; cropped to a square ≤256px; EXIF removed; 10 uploads per hour. F2"),
		body[avatarUpload](), item[responseForm.UserResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusTooManyRequests))
	g.DELETE("/avatar", h.RemoveAvatar).Doc(tag("profile"), sum("Remove profile picture"),
		item[responseForm.UserResponse](http.StatusOK))
}
