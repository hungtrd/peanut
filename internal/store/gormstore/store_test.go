package gormstore_test

import (
	"testing"

	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/store/gormstore"
	"github.com/hungtrd/peanut/internal/store/storetest"
)

func TestUserContract(t *testing.T) {
	pool := storetest.StartPostgres(t)
	db, err := gormstore.Open(pool)
	if err != nil {
		t.Fatal(err)
	}
	storetest.RunUserContract(t, func(t *testing.T) user.Store {
		storetest.Reset(t, pool)
		return gormstore.New(db, gormstore.UserRepos)
	})
}
