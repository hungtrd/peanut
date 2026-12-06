package client

import (
	"context"
	"net/http"

	apiauth "github.com/hungtrd/peanut/gen/api/client/auth"
	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// Authenticator checks credentials and opens a session.
type Authenticator interface {
	Login(ctx context.Context, username, password string) (token string, err error)
}

// SessionCookie is how the session token travels. Building the cookie here
// (net/http's Cookie type, not a framework's) keeps the handler neutral.
type SessionCookie struct {
	Name   string
	Secure bool
}

var _ apiauth.StrictServerInterface = (*Auth)(nil)

type Auth struct {
	authn  Authenticator
	cookie SessionCookie
}

func NewAuth(authn Authenticator, cookie SessionCookie) *Auth {
	if authn == nil {
		panic("client.NewAuth: nil authenticator")
	}
	return &Auth{authn: authn, cookie: cookie}
}

func (h *Auth) AuthLogin(ctx context.Context, req apiauth.AuthLoginRequestObject) (apiauth.AuthLoginResponseObject, error) {
	token, err := h.authn.Login(ctx, req.Body.Username, req.Body.Password)
	if err != nil {
		return nil, err
	}
	c := &http.Cookie{
		Name: h.cookie.Name, Value: token, Path: "/",
		HttpOnly: true, Secure: h.cookie.Secure, SameSite: http.SameSiteLaxMode,
	}
	return apiauth.AuthLogin302Response{Headers: apiauth.AuthLogin302ResponseHeaders{
		Location:  "/",
		SetCookie: c.String(),
	}}, nil
}

func (h *Auth) AuthMe(ctx context.Context, _ apiauth.AuthMeRequestObject) (apiauth.AuthMeResponseObject, error) {
	p, ok := appctx.PrincipalFrom(ctx)
	if !ok {
		return nil, apperr.Unauthorized("authentication required")
	}
	return apiauth.AuthMe200JSONResponse{UserId: p.UserID, Username: p.Username}, nil
}
