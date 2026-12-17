package responseForm

// UserResponse is the signed-in user as the client sees it.
// Never includes the internal integer ID (id-decision).
type UserResponse struct {
	ID          string  `json:"id" example:"01JDXYZ..."`
	Email       string  `json:"email" example:"mind@example.com"`
	DisplayName string  `json:"displayName" example:"มายด์"`
	AvatarURL   *string `json:"avatarUrl"`
	// MustChangePassword: logged in with an admin's temporary password; every
	// other API answers 403 PASSWORD_CHANGE_REQUIRED until PUT /api/auth/password (US-12.1 AC4).
	MustChangePassword bool `json:"mustChangePassword" example:"false"`
}
