package responseForm

// UserResponse is the signed-in user as the client sees it.
// Never includes the internal integer ID (id-decision).
type UserResponse struct {
	ID          string  `json:"id" example:"01JDXYZ..."`
	Email       string  `json:"email" example:"mind@example.com"`
	DisplayName string  `json:"displayName" example:"มายด์"`
	AvatarURL   *string `json:"avatarUrl"`
}
