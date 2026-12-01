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

// ChangePasswordRequest is the body of PUT /api/auth/password.
type ChangePasswordRequest struct {
	CurrentPassword    string `json:"currentPassword"`
	NewPassword        string `json:"newPassword"`
	NewPasswordConfirm string `json:"newPasswordConfirm"`
}

// UpdateProfileRequest is the body of PATCH /api/profile.
type UpdateProfileRequest struct {
	DisplayName string `json:"displayName" example:"มายด์"`
}
