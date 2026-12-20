package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// fileUpload documents the multipart upload.
type fileUpload struct {
	File    string `formData:"file" format:"binary" required:"true" description:"JPG/PNG/WebP up to 10 MB"`
	Purpose string `formData:"purpose" required:"true" enum:"checkin" description:"What the file is for"`
}

// RegisterFileRoutes mounts /api/files (signed-in only).
func RegisterFileRoutes(r *engine.Engine, h *handler.FileHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/files", engine.HandlerFunc(requireAuth))
	g.POST("", h.Upload).Doc(tag("files"), sum("Upload a photo to attach later"),
		desc("Type checked from content; upright from EXIF orientation; longest side ≤ 1,280px; re-encoded as JPEG "+
			"without EXIF/GPS. 30 uploads per person per day (Bangkok), failed tries included. "+
			"Attach it with fileId when checking in. ADR 0004, US-6.1 AC1.2, BR-L"),
		body[fileUpload](), item[responseForm.FileResponse](http.StatusCreated),
		errOf(http.StatusBadRequest), errOf(http.StatusTooManyRequests))
}
