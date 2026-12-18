package requestForm

// ClubSocketRequest opens a club's WebSocket (task 039). The session comes
// from the auth cookie; send the WebSocket upgrade headers.
type ClubSocketRequest struct {
	ClubID string `path:"clubId" required:"true"`
}
