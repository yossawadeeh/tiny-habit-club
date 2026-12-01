// Package constants holds app-wide constants.
package constants

import "time"

const (
	// AccessCookie carries the short-lived JWT. Path "/" so every API call sends it.
	AccessCookie = "thc_access"
	// RefreshCookie carries the opaque refresh token, only sent to the auth routes.
	RefreshCookie     = "thc_refresh"
	RefreshCookiePath = "/api/auth"

	AccessTokenTTL = 15 * time.Minute
	// SessionIdleTTL: a session lives 7 days from its last use (US-1.2 AC3).
	SessionIdleTTL = 7 * 24 * time.Hour

	// Login lockout (US-1.2 AC2, BR-L): 5 failures within 15 minutes locks the
	// email for 15 minutes counted from the 5th failure.
	LoginMaxFailures   = 5
	LoginFailureWindow = 15 * time.Minute
	LoginLockDuration  = 15 * time.Minute

	PasswordMinChars    = 8
	PasswordMaxChars    = 72
	DisplayNameMaxChars = 30
)
