// Package response writes every HTTP response in one envelope shape.
package response

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	apperror "tiny-habit-club/api/shared/error"
)

// Envelope is the JSON shape of every response.
type Envelope struct {
	Success bool       `json:"success"`
	Message string     `json:"message,omitempty"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

// ErrorBody is the error part of the envelope.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Success writes a success envelope.
func Success(c *gin.Context, status int, message string, data any) {
	c.JSON(status, Envelope{Success: true, Message: message, Data: data})
}

// Error writes an error envelope. Non-AppError values become 500 and their
// details are logged, never sent to the client.
func Error(c *gin.Context, err error) {
	ae, ok := apperror.As(err)
	if !ok {
		ae = apperror.Internal(err)
	}
	if ae.HTTPStatus >= http.StatusInternalServerError {
		slog.Error("request failed", "path", c.FullPath(), "code", ae.Code, "err", ae.Err)
	}
	c.AbortWithStatusJSON(ae.HTTPStatus, Envelope{
		Success: false,
		Error:   &ErrorBody{Code: ae.Code, Message: ae.Message},
	})
}
