package admin

import (
	"context"

	apiroles "github.com/hungtrd/peanut/gen/api/admin/roles"
	"github.com/hungtrd/peanut/internal/domain/user"
)

// RoleService is what the admin roles handler calls. *user.Service
// satisfies it.
type RoleService interface {
	Roles(ctx context.Context) ([]user.Role, error)
}

var _ apiroles.StrictServerInterface = (*Roles)(nil)

type Roles struct {
	svc RoleService
}

func NewRoles(svc RoleService) *Roles {
	if svc == nil {
		panic("admin.NewRoles: nil service")
	}
	return &Roles{svc: svc}
}

func (h *Roles) AdminRolesList(ctx context.Context, _ apiroles.AdminRolesListRequestObject) (apiroles.AdminRolesListResponseObject, error) {
	roles, err := h.svc.Roles(ctx)
	if err != nil {
		return nil, err
	}
	data := make([]apiroles.Role, 0, len(roles))
	for _, r := range roles {
		data = append(data, apiroles.Role{Code: r.Code, Name: r.Name})
	}
	n := int32(len(data))
	return apiroles.AdminRolesList200JSONResponse{Data: data, Total: int64(n), Page: 1, PageSize: n}, nil
}
