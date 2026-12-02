package usecase_test

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"tiny-habit-club/api/shared/constants"
	"tiny-habit-club/api/shared/utils"
)

// fakeTokens encodes "sid|expiryUnix|key" and checks expiry against the test
// clock. The real engine.JWT adapter has its own tests (infrastructure/token).
type fakeTokens struct {
	clock utils.Clock
	key   string
}

func (f fakeTokens) IssueAccess(sid string) (string, error) {
	exp := f.clock.Now().Add(constants.AccessTokenTTL).Unix()
	return sid + "|" + strconv.FormatInt(exp, 10) + "|" + f.key, nil
}

func (f fakeTokens) ParseAccess(token string) (string, error) {
	parts := strings.Split(token, "|")
	if len(parts) != 3 || parts[2] != f.key {
		return "", errors.New("bad token")
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || !f.clock.Now().Before(time.Unix(exp, 0)) {
		return "", errors.New("expired")
	}
	return parts[0], nil
}
