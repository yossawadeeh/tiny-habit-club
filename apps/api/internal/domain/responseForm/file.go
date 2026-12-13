package responseForm

// FileResponse is an uploaded file, ready to be attached by its id (ADR 0004).
type FileResponse struct {
	ID          string `json:"id" example:"01JD3V8Q4M7X2K9N5R6T8W0Y1Z"`
	ContentType string `json:"contentType" example:"image/jpeg"`
	SizeBytes   int    `json:"sizeBytes" example:"183204"`
	Width       int    `json:"width" example:"1280"`
	Height      int    `json:"height" example:"960"`
}
