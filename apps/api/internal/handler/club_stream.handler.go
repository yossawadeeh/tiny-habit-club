package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/constants"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
	"tiny-habit-club/api/shared/utils"
)

// streamWriteTimeout: a client that stops reading (its buffers full) makes a
// write fail after this long, so it can't hold the stream, and the session
// revocation that would close it, for ever.
const streamWriteTimeout = 10 * time.Second

// ClubStreamHandler serves the club's SSE stream (F9, task 020).
type ClubStreamHandler struct {
	uc    usecase.ClubStreamUsecase
	clock utils.Clock
}

// NewClubStreamHandler returns the ClubStreamHandler.
func NewClubStreamHandler(uc usecase.ClubStreamUsecase, clock utils.Clock) *ClubStreamHandler {
	return &ClubStreamHandler{uc: uc, clock: clock}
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
	rc := http.NewResponseController(c.Writer)
	// The server has no WriteTimeout (SSE), so nothing resets a deadline set
	// here: clear it, or a keep-alive connection's next request would fail.
	defer func() { _ = rc.SetWriteDeadline(time.Time{}) }()
	hdr := c.Writer.Header()
	hdr.Set("Content-Type", "text/event-stream")
	hdr.Set("Cache-Control", "no-store")
	hdr.Set("X-Accel-Buffering", "no") // proxies must not buffer the stream
	w := sseWriter{w: c.Writer, rc: rc, clock: h.clock}
	if err := w.deadline(); err != nil {
		_ = c.Context.Error(err) // logged with the request; the stream still works
	}
	c.Status(http.StatusOK)
	c.Writer.WriteHeaderNow()
	c.Writer.Flush()
	_ = s.Run(c.Request.Context(), w)
}

// sseWriter writes text/event-stream frames and flushes each one.
type sseWriter struct {
	w interface {
		io.Writer
		http.Flusher
	}
	rc    *http.ResponseController
	clock utils.Clock
}

// deadline gives the next write streamWriteTimeout to finish.
func (s sseWriter) deadline() error {
	return s.rc.SetWriteDeadline(s.clock.Now().Add(streamWriteTimeout))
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
	_ = s.deadline() // unsupported writers were reported when the stream opened
	if _, err := s.w.Write(p); err != nil {
		return err
	}
	s.w.Flush()
	return nil
}
