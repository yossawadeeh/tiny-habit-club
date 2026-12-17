package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/constants"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// ClubStreamHandler serves the club's SSE stream (F9, task 020).
type ClubStreamHandler struct{ uc usecase.ClubStreamUsecase }

// NewClubStreamHandler returns the ClubStreamHandler.
func NewClubStreamHandler(uc usecase.ClubStreamUsecase) *ClubStreamHandler {
	return &ClubStreamHandler{uc: uc}
}

// Stream checks membership before the first byte: outsiders get the same 404
// JSON as a missing club (E12). Then it streams until the client leaves, the
// session ends or the server stops.
func (h *ClubStreamHandler) Stream(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	token, _ := c.Cookie(constants.AccessCookie)
	last := c.GetHeader("Last-Event-ID")
	if last == "" {
		last = c.Query("lastEventId")
	}
	s, err := h.uc.Open(c.Request.Context(), p, token, c.Param("clubId"), last)
	if err != nil {
		response.Fail(c, err)
		return
	}
	defer s.Close()
	hdr := c.Writer.Header()
	hdr.Set("Content-Type", "text/event-stream")
	hdr.Set("Cache-Control", "no-store")
	hdr.Set("X-Accel-Buffering", "no") // proxies must not buffer the stream
	c.Status(http.StatusOK)
	c.Writer.WriteHeaderNow()
	c.Writer.Flush()
	_ = s.Run(c.Request.Context(), sseWriter{c.Writer})
}

// sseWriter writes text/event-stream frames and flushes each one.
type sseWriter struct {
	w interface {
		io.Writer
		http.Flusher
	}
}

func (s sseWriter) Event(id int64, typ string, data []byte) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "id: %d\nevent: %s\n", id, typ)
	for _, line := range bytes.Split(data, []byte("\n")) {
		b.WriteString("data: ")
		b.Write(line)
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	return s.write(b.Bytes())
}

func (s sseWriter) Comment(text string) error {
	return s.write([]byte(": " + text + "\n\n"))
}

func (s sseWriter) write(p []byte) error {
	if _, err := s.w.Write(p); err != nil {
		return err
	}
	s.w.Flush()
	return nil
}
