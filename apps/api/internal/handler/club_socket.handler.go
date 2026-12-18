package handler

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/coder/websocket"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// socketReadLimit bounds one client message. A chat message is at most 1,000
// characters (US-10.1 AC2), counted as graphemes: a Thai letter with its
// marks is about 9 bytes of UTF-8 and an emoji sequence can be 20 or more,
// plus the envelope. A longer message closes the connection (1009).
const socketReadLimit = 64 << 10

// ErrOriginNotAllowed: the upgrade came from a page of another site. The
// auth cookie would go along, so it is refused (cross-site WebSocket
// hijacking). Never shown in the app: a browser can't read it.
var ErrOriginNotAllowed = apperror.Forbidden("ORIGIN_NOT_ALLOWED", "ไม่อนุญาตให้เชื่อมต่อจากเว็บไซต์นี้")

// ClubSocketHandler serves the club's WebSocket (F10/F11, task 039, ADR 0005).
type ClubSocketHandler struct {
	uc      usecase.ClubSocketUsecase
	origins []string // allowed besides the API's own host (CORS_ORIGINS)
}

// NewClubSocketHandler returns the ClubSocketHandler.
func NewClubSocketHandler(uc usecase.ClubSocketUsecase, cfg *config.Config) *ClubSocketHandler {
	// Normalized once, so this handler's check and the library's
	// OriginPatterns (scheme://host) agree: "https://app.example/" in
	// CORS_ORIGINS must match the Origin "https://app.example".
	origins := make([]string, 0, len(cfg.CORSOrigins))
	for _, o := range cfg.CORSOrigins {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			origins = append(origins, o)
		}
	}
	return &ClubSocketHandler{uc: uc, origins: origins}
}

// Connect checks the origin and the membership before the upgrade (RequireAuth
// has checked the session): a refusal is an ordinary JSON error, an outsider
// gets the same 404 as a missing club (E12, RT-W1). Then the connection runs
// until it ends.
func (h *ClubSocketHandler) Connect(c *engine.Context) {
	if !h.originAllowed(c.Request) {
		response.Fail(c, ErrOriginNotAllowed)
		return
	}
	p, _ := middlewares.PrincipalFrom(c)
	token, _ := c.Cookie(constants.AccessCookie)
	s, err := h.uc.Open(c.Request.Context(), p, token, c.Param("clubId"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	defer s.Close()
	// The server's ReadTimeout doesn't reach the socket: net/http clears the
	// read deadline when the connection is hijacked (integration test).
	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{OriginPatterns: h.origins})
	if err != nil {
		return // Accept answered: 426 for a plain GET (the web client's probe)
	}
	conn.SetReadLimit(socketReadLimit)
	// After the upgrade the request's context is not a guide to the
	// connection's life (http.Hijacker); the socket ends on its own terms.
	_ = s.Run(context.WithoutCancel(c.Request.Context()), socketConn{conn})
}

// originAllowed: no Origin (not a browser), the API's own host (same origin,
// or the dev proxy that keeps Host), or one of CORS_ORIGINS.
func (h *ClubSocketHandler) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	for _, o := range h.origins {
		if strings.EqualFold(o, u.Scheme+"://"+u.Host) {
			return true
		}
	}
	return false
}

// errBinary: the client sent a binary message; only JSON text is spoken.
var errBinary = errors.New("binary message")

// socketConn adapts the library's connection to usecase.SocketConn.
type socketConn struct{ c *websocket.Conn }

func (s socketConn) Read(ctx context.Context) ([]byte, error) {
	typ, data, err := s.c.Read(ctx)
	if err != nil {
		return nil, err
	}
	if typ != websocket.MessageText {
		_ = s.c.Close(websocket.StatusCode(usecase.SocketCloseUnsupported), "text only")
		return nil, errBinary
	}
	return data, nil
}

func (s socketConn) Write(ctx context.Context, data []byte) error {
	return s.c.Write(ctx, websocket.MessageText, data)
}

func (s socketConn) Ping(ctx context.Context) error { return s.c.Ping(ctx) }

func (s socketConn) Close(code usecase.SocketCloseCode, reason string) error {
	return s.c.Close(websocket.StatusCode(code), reason)
}

func (s socketConn) CloseNow() error { return s.c.CloseNow() }
