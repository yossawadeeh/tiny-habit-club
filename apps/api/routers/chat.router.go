package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterChatRoutes mounts /api/clubs/{clubId}/messages (members only).
func RegisterChatRoutes(r *engine.Engine, h *handler.ChatHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId/messages", engine.HandlerFunc(requireAuth))
	g.GET("", h.History).Doc(tag("chat"), sum("The club's chat history, 50 messages a page"),
		desc("Active members only; anyone else gets the same 404 as a missing club (E12). Every member sees "+
			"every message of the club, from before they joined too (E13). The latest 50, oldest first "+
			"(US-10.1 AC8): pass nextBefore as before= for the 50 before them, until nextBefore is null "+
			"(the first message). The cursor is a seq, so messages sent while scrolling never repeat or skip "+
			"one. A bad cursor is CHAT_CURSOR_INVALID. Each message shows its sender as they are now: name, "+
			"picture (AC3, E11) and hasLeft for someone no longer in the club (AC11). Messages are sent and "+
			"received live on the club's WebSocket (chat.send, chat.ack, chat.resume, chat.message, chat.typing; see "+
			"ClubSocketMessage): this page's last seq is where chat.resume starts (RT-W6)."),
		body[requestForm.ChatHistoryQuery](), item[responseForm.ChatPageResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusNotFound))
}
