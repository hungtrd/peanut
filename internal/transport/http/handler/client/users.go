// Package client implements the strict server interfaces of the client
// module (tsp/client). It does not import any HTTP framework.
package client

import (
	"bytes"
	"context"

	"github.com/google/uuid"

	apiusers "github.com/hungtrd/peanut/gen/api/client/users"
	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/transport/http/handler/view"
)

// UserService is what the client users handler calls. *user.Service
// satisfies it.
type UserService interface {
	Create(ctx context.Context, p user.CreateParams) (user.User, error)
	Get(ctx context.Context, id uuid.UUID) (user.User, error)
	Avatar(ctx context.Context, id uuid.UUID) ([]byte, error)
}

var _ apiusers.StrictServerInterface = (*Users)(nil)

type Users struct {
	svc UserService
}

func NewUsers(svc UserService) *Users {
	if svc == nil {
		panic("client.NewUsers: nil service")
	}
	return &Users{svc: svc}
}

// Errors are returned, never written: the adapter sends every error through
// httpx.WriteError, so the error body is the same under every framework.

func (h *Users) UsersCreate(ctx context.Context, req apiusers.UsersCreateRequestObject) (apiusers.UsersCreateResponseObject, error) {
	u, err := h.svc.Create(ctx, user.CreateParams{Email: req.Body.Email, DisplayName: req.Body.DisplayName})
	if err != nil {
		return nil, err
	}
	return apiusers.UsersCreate201JSONResponse(view.User(u)), nil
}

func (h *Users) UsersGet(ctx context.Context, req apiusers.UsersGetRequestObject) (apiusers.UsersGetResponseObject, error) {
	u, err := h.svc.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apiusers.UsersGet200JSONResponse(view.User(u)), nil
}

func (h *Users) UsersAvatar(ctx context.Context, req apiusers.UsersAvatarRequestObject) (apiusers.UsersAvatarResponseObject, error) {
	img, err := h.svc.Avatar(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apiusers.UsersAvatar200ImagepngResponse{Body: bytes.NewReader(img), ContentLength: int64(len(img))}, nil
}
