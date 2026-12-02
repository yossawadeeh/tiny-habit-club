package usecase

// TokenIssuer issues and verifies short-lived access tokens. The subject is the
// session's public ID; the session row (not the token) decides whether the
// caller is still signed in, so logout takes effect at once (US-1.2 AC4).
// Implemented in infrastructure/token with banana's engine.JWT (ADR 0003), so
// usecases never import HTTP packages.
type TokenIssuer interface {
	IssueAccess(sessionPublicID string) (string, error)
	// ParseAccess returns the session public ID of a valid, unexpired token.
	ParseAccess(token string) (string, error)
}
