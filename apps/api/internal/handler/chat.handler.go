package handler

import (
	"strconv"

	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/response"
)

// ChatHandler serves the club's chat history (F10, US-10.1). Messages are
// sent and received on the club's WebSocket (task 040).
type ChatHandler struct{ uc usecase.ChatUsecase }

// NewChatHandler returns the ChatHandler.
func NewChatHandler(uc usecase.ChatUsecase) *ChatHandler { return &ChatHandler{uc: uc} }

func (h *ChatHandler) History(c *engine.Context) {
	p, _ := middlewares.PrincipalFrom(c)
	page, err := h.uc.History(c.Request.Context(), p.UserID, c.Param("clubId"), c.Query("before"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := responseForm.ChatPageResponse{Items: make([]responseForm.ChatMessageResponse, 0, len(page.Items))}
	for i := range page.Items {
		out.Items = append(out.Items, ToChatMessageResponse(&page.Items[i]))
	}
	if page.NextBefore != 0 {
		s := strconv.FormatInt(page.NextBefore, 10)
		out.NextBefore = &s
	}
	response.OK(c, out)
}

// ToChatMessageResponse is the history's form of a message: the same JSON as
// the socket's chat.message payload (test).
func ToChatMessageResponse(m *usecase.ChatMessage) responseForm.ChatMessageResponse {
	return responseForm.ChatMessageResponse{Seq: m.Seq, ClientMsgID: m.ClientMsgID, Body: m.Body, SentAt: m.SentAt,
		Sender: responseForm.ChatSenderResponse{ID: m.Sender.ID, DisplayName: m.Sender.DisplayName,
			AvatarURL: m.Sender.AvatarURL, HasLeft: m.Sender.HasLeft}}
}
