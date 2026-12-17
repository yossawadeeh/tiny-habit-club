package utils

// Principal is the authenticated caller, set on the request by the auth middleware.
type Principal struct {
	UserID          uint
	UserPublicID    string
	SessionID       uint
	SessionPublicID string
	// MustChangePassword: only the password change, me and logout are allowed
	// until the user sets a new password (US-12.1 AC4).
	MustChangePassword bool
}
