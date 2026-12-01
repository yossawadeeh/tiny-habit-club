package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AccessClaims is the payload of the short-lived access token.
// sub = user public ID, sid = session public ID.
type AccessClaims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

// Principal is the authenticated caller, set on the request by the auth middleware.
type Principal struct {
	UserID          uint
	UserPublicID    string
	SessionID       uint
	SessionPublicID string
}

// SignAccessToken creates an HS256 JWT valid for ttl from now.
func SignAccessToken(secret []byte, userPublicID, sessionPublicID string, now time.Time, ttl time.Duration) (string, error) {
	claims := AccessClaims{
		SessionID: sessionPublicID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userPublicID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

// ParseAccessToken verifies signature, algorithm and expiry against now.
func ParseAccessToken(secret []byte, token string, now time.Time) (*AccessClaims, error) {
	claims := &AccessClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(func() time.Time { return now }),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if !parsed.Valid || claims.Subject == "" || claims.SessionID == "" {
		return nil, errors.New("invalid access token")
	}
	return claims, nil
}

// ParseAccessTokenIgnoringExpiry verifies signature and algorithm only. Used to
// identify which session to revoke on logout after the token has expired.
func ParseAccessTokenIgnoringExpiry(secret []byte, token string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithoutClaimsValidation(),
	)
	if err != nil {
		return nil, err
	}
	if claims.SessionID == "" {
		return nil, errors.New("invalid access token")
	}
	return claims, nil
}
