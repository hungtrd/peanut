package storetest

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/platform/dberr"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// RunUserContract checks that a user.Store behaves the way the domain
// expects. newStore must hand back a store on an empty database.
func RunUserContract(t *testing.T, newStore func(t *testing.T) user.Store) {
	ctx := context.Background()

	t.Run("insert then get round-trips and fills generated columns", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		u, err := r.Insert(ctx, user.NewUser{Email: "a@example.com", DisplayName: "A"})
		mustNoErr(t, err)
		if u.ID == 0 || u.PublicID == uuid.Nil || u.CreatedAt.IsZero() {
			t.Fatalf("generated columns not filled: %+v", u)
		}
		got, err := r.GetByPublicID(ctx, u.PublicID)
		mustNoErr(t, err)
		if got.ID != u.ID || got.Email != u.Email || got.DisplayName != u.DisplayName ||
			!got.CreatedAt.Equal(u.CreatedAt) {
			t.Fatalf("round trip: inserted %+v, got %+v", u, got)
		}
	})

	t.Run("duplicate email is ErrConflict", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		_, err := r.Insert(ctx, user.NewUser{Email: "dup@example.com", DisplayName: "A"})
		mustNoErr(t, err)
		_, err = r.Insert(ctx, user.NewUser{Email: "dup@example.com", DisplayName: "B"})
		mustIs(t, err, dberr.ErrConflict)
	})

	t.Run("unknown id is ErrNotFound on get and delete", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		_, err := r.GetByPublicID(ctx, uuid.New())
		mustIs(t, err, dberr.ErrNotFound)
		mustIs(t, r.DeleteByPublicID(ctx, uuid.New()), dberr.ErrNotFound)
	})

	t.Run("delete removes the row", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		u, err := r.Insert(ctx, user.NewUser{Email: "d@example.com", DisplayName: "D"})
		mustNoErr(t, err)
		mustNoErr(t, r.DeleteByPublicID(ctx, u.PublicID))
		_, err = r.GetByPublicID(ctx, u.PublicID)
		mustIs(t, err, dberr.ErrNotFound)
	})

	t.Run("list pages in id order and count counts all", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		empty, err := r.List(ctx, 10, 0)
		mustNoErr(t, err)
		if empty == nil || len(empty) != 0 {
			t.Fatalf("empty list must be a non-nil empty slice, got %#v", empty)
		}
		for _, e := range []string{"1@x.io", "2@x.io", "3@x.io"} {
			_, err := r.Insert(ctx, user.NewUser{Email: e, DisplayName: e})
			mustNoErr(t, err)
		}
		page, err := r.List(ctx, 2, 1)
		mustNoErr(t, err)
		if len(page) != 2 || page[0].Email != "2@x.io" || page[1].Email != "3@x.io" {
			t.Fatalf("page: %+v", page)
		}
		n, err := r.Count(ctx)
		mustNoErr(t, err)
		if n != 3 {
			t.Fatalf("count = %d, want 3", n)
		}
	})

	t.Run("roles: lookup skips unknown codes, codes come back sorted, duplicate is ErrConflict", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		u, err := r.Insert(ctx, user.NewUser{Email: "r@example.com", DisplayName: "R"})
		mustNoErr(t, err)
		ids, err := r.RoleIDsByCodes(ctx, []string{"viewer", "admin", "nope"})
		mustNoErr(t, err)
		if len(ids) != 2 || ids["admin"] == 0 || ids["viewer"] == 0 {
			t.Fatalf("role ids: %v", ids)
		}
		mustNoErr(t, r.AddRole(ctx, u.ID, ids["viewer"]))
		mustNoErr(t, r.AddRole(ctx, u.ID, ids["admin"]))
		mustIs(t, r.AddRole(ctx, u.ID, ids["admin"]), dberr.ErrConflict)
		codes, err := r.RoleCodes(ctx, u.ID)
		mustNoErr(t, err)
		if !slices.Equal(codes, []string{"admin", "viewer"}) {
			t.Fatalf("codes: %v", codes)
		}
		none, err := r.RoleCodes(ctx, 999)
		mustNoErr(t, err)
		if none == nil || len(none) != 0 {
			t.Fatalf("no roles must be a non-nil empty slice, got %#v", none)
		}
	})

	t.Run("roles: catalogue in code order, clear removes all and tolerates none", func(t *testing.T) {
		r := newStore(t).Repos().Users()
		roles, err := r.ListRoles(ctx)
		mustNoErr(t, err)
		if len(roles) != 2 || roles[0] != (user.Role{Code: "admin", Name: "Administrator"}) || roles[1].Code != "viewer" {
			t.Fatalf("catalogue: %+v", roles)
		}
		u, err := r.Insert(ctx, user.NewUser{Email: "cl@example.com", DisplayName: "CL"})
		mustNoErr(t, err)
		mustNoErr(t, r.ClearRoles(ctx, u.ID))
		ids, err := r.RoleIDsByCodes(ctx, []string{"admin"})
		mustNoErr(t, err)
		mustNoErr(t, r.AddRole(ctx, u.ID, ids["admin"]))
		mustNoErr(t, r.ClearRoles(ctx, u.ID))
		codes, err := r.RoleCodes(ctx, u.ID)
		mustNoErr(t, err)
		if len(codes) != 0 {
			t.Fatalf("roles left after clear: %v", codes)
		}
	})

	t.Run("WithTx commits on nil", func(t *testing.T) {
		s := newStore(t)
		var id uuid.UUID
		mustNoErr(t, s.WithTx(ctx, func(tx user.Repos) error {
			u, err := tx.Users().Insert(ctx, user.NewUser{Email: "c@example.com", DisplayName: "C"})
			id = u.PublicID
			return err
		}))
		_, err := s.Repos().Users().GetByPublicID(ctx, id)
		mustNoErr(t, err)
	})

	t.Run("WithTx rolls back on error", func(t *testing.T) {
		s := newStore(t)
		boom := errors.New("boom")
		var id uuid.UUID
		err := s.WithTx(ctx, func(tx user.Repos) error {
			u, err := tx.Users().Insert(ctx, user.NewUser{Email: "rb@example.com", DisplayName: "RB"})
			mustNoErr(t, err)
			id = u.PublicID
			return boom
		})
		mustIs(t, err, boom)
		_, err = s.Repos().Users().GetByPublicID(ctx, id)
		mustIs(t, err, dberr.ErrNotFound)
	})

	t.Run("WithTx rolls back on panic and re-panics", func(t *testing.T) {
		s := newStore(t)
		var id uuid.UUID
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("panic was swallowed")
				}
			}()
			_ = s.WithTx(ctx, func(tx user.Repos) error {
				u, err := tx.Users().Insert(ctx, user.NewUser{Email: "p@example.com", DisplayName: "P"})
				mustNoErr(t, err)
				id = u.PublicID
				panic("boom")
			})
		}()
		_, err := s.Repos().Users().GetByPublicID(ctx, id)
		mustIs(t, err, dberr.ErrNotFound)
	})

	t.Run("service: unknown role rolls back the user", func(t *testing.T) {
		s := newStore(t)
		svc := user.New(s)
		_, err := svc.Create(ctx, user.CreateParams{Email: "x@example.com", DisplayName: "X", Roles: []string{"admin", "ghost"}})
		if !apperr.Is(err, user.ErrRoleUnknown) {
			t.Fatalf("want ROLE_UNKNOWN, got %v", err)
		}
		n, err := s.Repos().Users().Count(ctx)
		mustNoErr(t, err)
		if n != 0 {
			t.Fatalf("user survived the rollback: count = %d", n)
		}
	})

	t.Run("service: create with roles then get", func(t *testing.T) {
		svc := user.New(newStore(t))
		u, err := svc.Create(ctx, user.CreateParams{Email: "ok@example.com", DisplayName: "OK", Roles: []string{"viewer", "admin", "admin"}})
		mustNoErr(t, err)
		got, err := svc.Get(ctx, u.PublicID)
		mustNoErr(t, err)
		if !slices.Equal(got.Roles, []string{"admin", "viewer"}) {
			t.Fatalf("roles: %v", got.Roles)
		}
		_, err = svc.Create(ctx, user.CreateParams{Email: "ok@example.com", DisplayName: "again"})
		if !apperr.Is(err, user.ErrEmailTaken) {
			t.Fatalf("want USER_EMAIL_TAKEN, got %v", err)
		}
	})

	t.Run("service: set roles replaces, unknown role changes nothing, unknown user is USER_NOT_FOUND", func(t *testing.T) {
		svc := user.New(newStore(t))
		u, err := svc.Create(ctx, user.CreateParams{Email: "sr@example.com", DisplayName: "SR", Roles: []string{"viewer"}})
		mustNoErr(t, err)

		got, err := svc.SetRoles(ctx, u.PublicID, []string{"admin"})
		mustNoErr(t, err)
		if !slices.Equal(got.Roles, []string{"admin"}) {
			t.Fatalf("returned roles: %v", got.Roles)
		}

		_, err = svc.SetRoles(ctx, u.PublicID, []string{"viewer", "ghost"})
		if !apperr.Is(err, user.ErrRoleUnknown) {
			t.Fatalf("want ROLE_UNKNOWN, got %v", err)
		}
		after, err := svc.Get(ctx, u.PublicID)
		mustNoErr(t, err)
		if !slices.Equal(after.Roles, []string{"admin"}) {
			t.Fatalf("failed set roles leaked: %v", after.Roles)
		}

		cleared, err := svc.SetRoles(ctx, u.PublicID, []string{})
		mustNoErr(t, err)
		if len(cleared.Roles) != 0 {
			t.Fatalf("clear: %v", cleared.Roles)
		}

		_, err = svc.SetRoles(ctx, uuid.New(), []string{"admin"})
		if !apperr.Is(err, user.ErrNotFound) {
			t.Fatalf("want USER_NOT_FOUND, got %v", err)
		}
	})
}

func mustNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func mustIs(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("want %v, got %v", target, err)
	}
}
