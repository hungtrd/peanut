// Package user owns the users, roles and user_roles tables. It knows neither
// the HTTP framework nor the database library: both reach it through ports.
package user

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/platform/dberr"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// The codes this domain returns. The client translates them (errors.<CODE>);
// each also needs a variant in the ErrorCode union of tsp/models/error.tsp.
var (
	ErrEmailTaken  = apperr.Define("USER_EMAIL_TAKEN", apperr.KindConflict)
	ErrNotFound    = apperr.Define("USER_NOT_FOUND", apperr.KindNotFound)
	ErrRoleUnknown = apperr.Define("ROLE_UNKNOWN", apperr.KindBadRequest)
)

func notFound() error { return ErrNotFound.New("user not found") }

type User struct {
	ID          int64
	PublicID    uuid.UUID
	Email       string
	DisplayName string
	Roles       []string
	CreatedAt   time.Time
}

type Role struct {
	Code string
	Name string
}

type NewUser struct {
	Email       string
	DisplayName string
}

type CreateParams struct {
	Email       string
	DisplayName string
	Roles       []string
}

type ListResult struct {
	Items []User
	Total int64
}

type Service struct {
	store Store
}

// New panics on a nil store: a missing dependency fails at startup, not on
// the first request.
func New(store Store) *Service {
	if store == nil {
		panic("user.New: nil store")
	}
	return &Service{store: store}
}

// Create inserts the user and its roles in one transaction; an unknown role
// rolls back the user too.
func (s *Service) Create(ctx context.Context, p CreateParams) (User, error) {
	roles := dedupSorted(p.Roles)
	var out User
	err := s.store.WithTx(ctx, func(tx Repos) error {
		u, err := tx.Users().Insert(ctx, NewUser{Email: p.Email, DisplayName: p.DisplayName})
		if errors.Is(err, dberr.ErrConflict) {
			return ErrEmailTaken.New("email already registered").WithParams(map[string]string{"email": p.Email})
		}
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		if err := assignRoles(ctx, tx, u.ID, roles); err != nil {
			return err
		}
		u.Roles = roles
		out = u
		return nil
	})
	return out, err
}

// SetRoles replaces the user's roles with codes in one transaction. An unknown
// code changes nothing.
func (s *Service) SetRoles(ctx context.Context, id uuid.UUID, codes []string) (User, error) {
	roles := dedupSorted(codes)
	var out User
	err := s.store.WithTx(ctx, func(tx Repos) error {
		u, err := tx.Users().GetByPublicID(ctx, id)
		if errors.Is(err, dberr.ErrNotFound) {
			return notFound()
		}
		if err != nil {
			return fmt.Errorf("get user: %w", err)
		}
		if err := tx.Users().ClearRoles(ctx, u.ID); err != nil {
			return fmt.Errorf("clear roles: %w", err)
		}
		if err := assignRoles(ctx, tx, u.ID, roles); err != nil {
			return err
		}
		u.Roles = roles
		out = u
		return nil
	})
	return out, err
}

// Roles returns the role catalogue.
func (s *Service) Roles(ctx context.Context) ([]Role, error) {
	roles, err := s.store.Repos().Users().ListRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	return roles, nil
}

// assignRoles grants codes to the user inside tx. An unknown code is a
// ROLE_UNKNOWN whose detail has the shape pkg/validator gives a field, with
// the business check "exists" as its code. A role code is not secret, so the
// detail names it.
func assignRoles(ctx context.Context, tx Repos, userID int64, codes []string) error {
	if len(codes) == 0 {
		return nil
	}
	ids, err := tx.Users().RoleIDsByCodes(ctx, codes)
	if err != nil {
		return fmt.Errorf("load roles: %w", err)
	}
	for _, code := range codes {
		roleID, ok := ids[code]
		if !ok {
			return ErrRoleUnknown.New("unknown role " + code).
				WithParams(map[string]string{"role": code}).
				WithDetails(apperr.Detail{Field: "roles", Code: "exists", Params: map[string]string{"value": code}})
		}
		if err := tx.Users().AddRole(ctx, userID, roleID); err != nil {
			return fmt.Errorf("add role: %w", err)
		}
	}
	return nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (User, error) {
	r := s.store.Repos().Users()
	u, err := r.GetByPublicID(ctx, id)
	if errors.Is(err, dberr.ErrNotFound) {
		return User{}, notFound()
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	if u.Roles, err = r.RoleCodes(ctx, u.ID); err != nil {
		return User{}, fmt.Errorf("load roles: %w", err)
	}
	return u, nil
}

func (s *Service) List(ctx context.Context, page, pageSize int32) (ListResult, error) {
	r := s.store.Repos().Users()
	items, err := r.List(ctx, pageSize, (page-1)*pageSize)
	if err != nil {
		return ListResult{}, fmt.Errorf("list users: %w", err)
	}
	total, err := r.Count(ctx)
	if err != nil {
		return ListResult{}, fmt.Errorf("count users: %w", err)
	}
	for i := range items {
		if items[i].Roles, err = r.RoleCodes(ctx, items[i].ID); err != nil {
			return ListResult{}, fmt.Errorf("load roles: %w", err)
		}
	}
	return ListResult{Items: items, Total: total}, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.store.Repos().Users().DeleteByPublicID(ctx, id)
	if errors.Is(err, dberr.ErrNotFound) {
		return notFound()
	}
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}

// Avatar renders a one-pixel PNG for an existing user: enough to exercise a
// binary response.
func (s *Service) Avatar(ctx context.Context, id uuid.UUID) ([]byte, error) {
	if _, err := s.store.Repos().Users().GetByPublicID(ctx, id); errors.Is(err, dberr.ErrNotFound) {
		return nil, notFound()
	} else if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: id[0], G: id[1], B: id[2], A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode avatar: %w", err)
	}
	return buf.Bytes(), nil
}

func dedupSorted(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}
