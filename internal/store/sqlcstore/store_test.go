package sqlcstore_test

import (
	"testing"

	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/store/sqlcstore"
	"github.com/hungtrd/peanut/internal/store/storetest"
)

func TestUserContract(t *testing.T) {
	pool := storetest.StartPostgres(t)
	storetest.RunUserContract(t, func(t *testing.T) user.Store {
		storetest.Reset(t, pool)
		return sqlcstore.New(pool, sqlcstore.UserRepos)
	})
}
