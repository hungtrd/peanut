package bootstrap

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// SessionAuth logs a client in and resolves its session cookie. It stands in
// for an identity domain: any username with the password "secret" logs in,
// and the session is the username signed with HMAC-SHA256, so no table is
// needed. Replace it with a domain that owns users' credentials and sessions.
type SessionAuth struct {
	key []byte
}

func NewSessionAuth(key string) *SessionAuth {
	if key == "" {
		panic("bootstrap.NewSessionAuth: empty session key")
	}
	return &SessionAuth{key: []byte(key)}
}

func (a *SessionAuth) Login(_ context.Context, username, password string) (string, error) {
	if password != "secret" {
		return "", apperr.Unauthorized("invalid credentials")
	}
	payload := base64.RawURLEncoding.EncodeToString([]byte(username))
	return payload + "." + a.sign(payload), nil
}

func (a *SessionAuth) Resolve(_ context.Context, token string) (appctx.Principal, bool) {
	payload, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(a.sign(payload))) {
		return appctx.Principal{}, false
	}
	name, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return appctx.Principal{}, false
	}
	return appctx.Principal{
		UserID:   uuid.NewSHA1(uuid.NameSpaceURL, name),
		Username: string(name),
	}, true
}

func (a *SessionAuth) sign(payload string) string {
	m := hmac.New(sha256.New, a.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
