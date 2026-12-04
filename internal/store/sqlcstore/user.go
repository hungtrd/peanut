package sqlcstore

import (
	"context"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/gen/sqlc"
	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/platform/dberr"
)

// UserRepos builds the user domain's repositories on q.
func UserRepos(q *sqlc.Queries) user.Repos { return userRepos{q: q} }

type userRepos struct{ q *sqlc.Queries }

func (r userRepos) Users() user.UserRepo { return userRepo(r) }

type userRepo struct{ q *sqlc.Queries }

var _ user.UserRepo = userRepo{}

func toUser(row sqlc.User) user.User {
	return user.User{
		ID:          row.ID,
		PublicID:    row.PublicID,
		Email:       row.Email,
		DisplayName: row.DisplayName,
		CreatedAt:   row.CreatedAt,
	}
}

func (r userRepo) Insert(ctx context.Context, u user.NewUser) (user.User, error) {
	row, err := r.q.InsertUser(ctx, sqlc.InsertUserParams{Email: u.Email, DisplayName: u.DisplayName})
	if err != nil {
		return user.User{}, translate("insert user", err)
	}
	return toUser(row), nil
}

func (r userRepo) GetByPublicID(ctx context.Context, id uuid.UUID) (user.User, error) {
	row, err := r.q.GetUserByPublicID(ctx, id)
	if err != nil {
		return user.User{}, translate("get user", err)
	}
	return toUser(row), nil
}

func (r userRepo) List(ctx context.Context, limit, offset int32) ([]user.User, error) {
	rows, err := r.q.ListUsers(ctx, sqlc.ListUsersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, translate("list users", err)
	}
	out := make([]user.User, 0, len(rows))
	for _, row := range rows {
		out = append(out, toUser(row))
	}
	return out, nil
}

func (r userRepo) Count(ctx context.Context) (int64, error) {
	n, err := r.q.CountUsers(ctx)
	return n, translate("count users", err)
}

func (r userRepo) DeleteByPublicID(ctx context.Context, id uuid.UUID) error {
	n, err := r.q.DeleteUserByPublicID(ctx, id)
	if err != nil {
		return translate("delete user", err)
	}
	if n == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (r userRepo) RoleIDsByCodes(ctx context.Context, codes []string) (map[string]int64, error) {
	rows, err := r.q.ListRolesByCodes(ctx, codes)
	if err != nil {
		return nil, translate("list roles", err)
	}
	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.Code] = row.ID
	}
	return out, nil
}

func (r userRepo) AddRole(ctx context.Context, userID, roleID int64) error {
	return translate("add role", r.q.InsertUserRole(ctx, sqlc.InsertUserRoleParams{UserID: userID, RoleID: roleID}))
}

func (r userRepo) RoleCodes(ctx context.Context, userID int64) ([]string, error) {
	codes, err := r.q.ListRoleCodesByUser(ctx, userID)
	return codes, translate("list role codes", err)
}

func (r userRepo) ClearRoles(ctx context.Context, userID int64) error {
	return translate("clear roles", r.q.DeleteUserRoles(ctx, userID))
}

func (r userRepo) ListRoles(ctx context.Context) ([]user.Role, error) {
	rows, err := r.q.ListRoles(ctx)
	if err != nil {
		return nil, translate("list roles", err)
	}
	out := make([]user.Role, 0, len(rows))
	for _, row := range rows {
		out = append(out, user.Role{Code: row.Code, Name: row.Name})
	}
	return out, nil
}
