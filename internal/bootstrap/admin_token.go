package bootstrap

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/appctx"
)

// AdminToken resolves the admin module's bearer token: one shared secret from
// the configuration. It stands in for real admin authentication (accounts,
// short-lived tokens, MFA); the admin module only needs a principal in ctx.
type AdminToken struct {
	sum [sha256.Size]byte
}

func NewAdminToken(token string) *AdminToken {
	if len(token) < 16 {
		panic("bootstrap.NewAdminToken: token must be at least 16 characters")
	}
	return &AdminToken{sum: sha256.Sum256([]byte(token))}
}

var adminPrincipal = appctx.Principal{
	UserID:   uuid.NewSHA1(uuid.NameSpaceURL, []byte("admin")),
	Username: "admin",
}

// Resolve compares hashes in constant time, so neither the content nor the
// length of the token leaks through timing.
func (a *AdminToken) Resolve(_ context.Context, token string) (appctx.Principal, bool) {
	sum := sha256.Sum256([]byte(token))
	if subtle.ConstantTimeCompare(sum[:], a.sum[:]) != 1 {
		return appctx.Principal{}, false
	}
	return adminPrincipal, true
}
