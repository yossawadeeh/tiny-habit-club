package handler_test

import (
	"encoding/json"
	"testing"

	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/internal/usecase"
)

// A message reads the same in the history as on the socket (chat.ack,
// chat.message), so the web treats both alike.
func TestHistoryMessageIsTheSocketMessage(t *testing.T) {
	url := "https://s3/avatar"
	for _, m := range []usecase.ChatMessage{
		{Seq: 3, ClientMsgID: "c-1", Body: "ไปวิ่งกัน", SentAt: "2026-11-25T07:03:00+07:00",
			Sender: usecase.ChatSender{ID: "u1", DisplayName: "มายด์", AvatarURL: &url, HasLeft: true}},
		{Seq: 4, ClientMsgID: "c-2", Body: "x", SentAt: "2026-11-25T07:04:00+07:00",
			Sender: usecase.ChatSender{ID: "u2", DisplayName: "บอส"}},
	} {
		socket, _ := json.Marshal(m)
		history, _ := json.Marshal(handler.ToChatMessageResponse(&m))
		if string(socket) != string(history) {
			t.Fatalf("socket %s\nhistory %s", socket, history)
		}
	}
}
