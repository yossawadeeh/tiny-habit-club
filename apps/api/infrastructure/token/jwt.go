// Package token adapts banana's engine.JWT (engine/plugin-jwt) to the
// usecase.TokenIssuer port, so usecases never import HTTP packages (ADR 0003).
package token

import (
	"errors"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/constants"
)

type jwtIssuer struct{ jwt *engine.JWT }

// NewTokenIssuer returns the access-token issuer (HS512, 15 minutes).
func NewTokenIssuer(cfg *config.Config) usecase.TokenIssuer {
	return newJWTIssuer(string(cfg.JWTSecret), constants.AccessTokenTTL)
}

func newJWTIssuer(secret string, ttl time.Duration) *jwtIssuer {
	return &jwtIssuer{jwt: engine.NewJWT(secret, ttl)}
}

// IssueAccess puts the session public ID in "sub" (ADR 0003: the template's
// Claims has no session field, and the session row decides validity).
func (j *jwtIssuer) IssueAccess(sessionPublicID string) (string, error) {
	return j.jwt.Issue(sessionPublicID, engine.RoleNormal)
}

func (j *jwtIssuer) ParseAccess(tok string) (string, error) {
	claims, err := j.jwt.Parse(tok)
	if err != nil {
		return "", err
	}
	if claims.Subject == "" {
		return "", errors.New("token has no subject")
	}
	return claims.Subject, nil
}
