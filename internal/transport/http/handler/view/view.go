// Package view maps domain types to the wire types in internal/dto that
// several modules share. It lives with the handlers, not in dto, so that dto
// (imported by every generated package) stays free of the domain.
package view

import (
	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/dto"
)

// User is the user as every module shows it. Roles is never null on the wire.
func User(u user.User) dto.User {
	roles := u.Roles
	if roles == nil {
		roles = []string{}
	}
	return dto.User{
		ID:          u.PublicID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Roles:       roles,
		CreatedAt:   u.CreatedAt.UTC(),
	}
}

// Users maps a page of users.
func Users(us []user.User) []dto.User {
	out := make([]dto.User, 0, len(us))
	for _, u := range us {
		out = append(out, User(u))
	}
	return out
}
