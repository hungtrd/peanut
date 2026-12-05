// Package admin implements the strict server interfaces of the admin module
// (tsp/admin). It does not import any HTTP framework.
package admin

import (
	"context"

	"github.com/google/uuid"

	apiusers "github.com/hungtrd/peanut/gen/api/admin/users"
	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/transport/http/handler/view"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
)

// UserService is what the admin users handler calls. *user.Service
// satisfies it.
type UserService interface {
	List(ctx context.Context, page, pageSize int32) (user.ListResult, error)
	Get(ctx context.Context, id uuid.UUID) (user.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	SetRoles(ctx context.Context, id uuid.UUID, codes []string) (user.User, error)
}

var _ apiusers.StrictServerInterface = (*Users)(nil)

type Users struct {
	svc UserService
}

func NewUsers(svc UserService) *Users {
	if svc == nil {
		panic("admin.NewUsers: nil service")
	}
	return &Users{svc: svc}
}

func (h *Users) AdminUsersList(ctx context.Context, req apiusers.AdminUsersListRequestObject) (apiusers.AdminUsersListResponseObject, error) {
	page, size := httpx.Paginate(req.Params.Page, req.Params.PageSize)
	res, err := h.svc.List(ctx, page, size)
	if err != nil {
		return nil, err
	}
	return apiusers.AdminUsersList200JSONResponse{Data: view.Users(res.Items), Total: res.Total, Page: page, PageSize: size}, nil
}

func (h *Users) AdminUsersGet(ctx context.Context, req apiusers.AdminUsersGetRequestObject) (apiusers.AdminUsersGetResponseObject, error) {
	u, err := h.svc.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apiusers.AdminUsersGet200JSONResponse(view.User(u)), nil
}

func (h *Users) AdminUsersDelete(ctx context.Context, req apiusers.AdminUsersDeleteRequestObject) (apiusers.AdminUsersDeleteResponseObject, error) {
	if err := h.svc.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return apiusers.AdminUsersDelete204Response{}, nil
}

func (h *Users) AdminUsersSetRoles(ctx context.Context, req apiusers.AdminUsersSetRolesRequestObject) (apiusers.AdminUsersSetRolesResponseObject, error) {
	u, err := h.svc.SetRoles(ctx, req.Id, req.Body.Roles)
	if err != nil {
		return nil, err
	}
	return apiusers.AdminUsersSetRoles200JSONResponse(view.User(u)), nil
}
