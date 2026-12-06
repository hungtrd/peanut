package gormstore

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/platform/dberr"
)

// Rows mirror the goose schema. They stay in this package: the domain sees
// user.User only.
type userRow struct {
	ID          int64     `gorm:"primaryKey"`
	PublicID    uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()"`
	Email       string
	DisplayName string
	CreatedAt   time.Time `gorm:"default:now()"`
}

func (userRow) TableName() string { return "users" }

type roleRow struct {
	ID   int64 `gorm:"primaryKey"`
	Code string
	Name string
}

func (roleRow) TableName() string { return "roles" }

type userRoleRow struct {
	UserID int64 `gorm:"primaryKey;autoIncrement:false"`
	RoleID int64 `gorm:"primaryKey;autoIncrement:false"`
}

func (userRoleRow) TableName() string { return "user_roles" }

// UserRepos builds the user domain's repositories on db.
func UserRepos(db *gorm.DB) user.Repos { return userRepos{db: db} }

type userRepos struct{ db *gorm.DB }

func (r userRepos) Users() user.UserRepo { return userRepo(r) }

type userRepo struct{ db *gorm.DB }

var _ user.UserRepo = userRepo{}

func toUser(row userRow) user.User {
	return user.User{
		ID:          row.ID,
		PublicID:    row.PublicID,
		Email:       row.Email,
		DisplayName: row.DisplayName,
		CreatedAt:   row.CreatedAt,
	}
}

func (r userRepo) Insert(ctx context.Context, u user.NewUser) (user.User, error) {
	row := userRow{Email: u.Email, DisplayName: u.DisplayName}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return user.User{}, translate("insert user", err)
	}
	return toUser(row), nil
}

func (r userRepo) GetByPublicID(ctx context.Context, id uuid.UUID) (user.User, error) {
	var row userRow
	if err := r.db.WithContext(ctx).Where("public_id = ?", id).Take(&row).Error; err != nil {
		return user.User{}, translate("get user", err)
	}
	return toUser(row), nil
}

func (r userRepo) List(ctx context.Context, limit, offset int32) ([]user.User, error) {
	var rows []userRow
	err := r.db.WithContext(ctx).Order("id").Limit(int(limit)).Offset(int(offset)).Find(&rows).Error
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
	var n int64
	err := r.db.WithContext(ctx).Model(&userRow{}).Count(&n).Error
	return n, translate("count users", err)
}

func (r userRepo) DeleteByPublicID(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("public_id = ?", id).Delete(&userRow{})
	if res.Error != nil {
		return translate("delete user", res.Error)
	}
	if res.RowsAffected == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (r userRepo) RoleIDsByCodes(ctx context.Context, codes []string) (map[string]int64, error) {
	var rows []roleRow
	if err := r.db.WithContext(ctx).Where("code IN ?", codes).Find(&rows).Error; err != nil {
		return nil, translate("list roles", err)
	}
	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.Code] = row.ID
	}
	return out, nil
}

func (r userRepo) AddRole(ctx context.Context, userID, roleID int64) error {
	return translate("add role", r.db.WithContext(ctx).Create(&userRoleRow{UserID: userID, RoleID: roleID}).Error)
}

func (r userRepo) RoleCodes(ctx context.Context, userID int64) ([]string, error) {
	codes := []string{}
	err := r.db.WithContext(ctx).Table("user_roles AS ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ?", userID).
		Order("r.code").
		Pluck("r.code", &codes).Error
	return codes, translate("list role codes", err)
}

func (r userRepo) ClearRoles(ctx context.Context, userID int64) error {
	return translate("clear roles", r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&userRoleRow{}).Error)
}

func (r userRepo) ListRoles(ctx context.Context) ([]user.Role, error) {
	var rows []roleRow
	if err := r.db.WithContext(ctx).Order("code").Find(&rows).Error; err != nil {
		return nil, translate("list roles", err)
	}
	out := make([]user.Role, 0, len(rows))
	for _, row := range rows {
		out = append(out, user.Role{Code: row.Code, Name: row.Name})
	}
	return out, nil
}
