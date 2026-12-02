package utils

// Principal is the authenticated caller, set on the request by the auth middleware.
type Principal struct {
	UserID          uint
	UserPublicID    string
	SessionID       uint
	SessionPublicID string
}
