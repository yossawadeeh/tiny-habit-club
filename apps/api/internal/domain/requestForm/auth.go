package requestForm

// RegisterRequest is the body of POST /api/auth/register.
type RegisterRequest struct {
	Email           string `json:"email" example:"mind@example.com"`
	Password        string `json:"password" example:"secret-pass"`
	PasswordConfirm string `json:"passwordConfirm" example:"secret-pass"`
	DisplayName     string `json:"displayName" example:"มายด์"`
}

// LoginRequest is the body of POST /api/auth/login.
type LoginRequest struct {
	Email    string `json:"email" example:"mind@example.com"`
	Password string `json:"password" example:"secret-pass"`
}
