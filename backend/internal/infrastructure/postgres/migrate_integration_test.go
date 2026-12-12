//go:build integration

package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/kitsada8621/sayspend-app/migrations"
)

func TestMigrateOnRealPostgres(t *testing.T) {
	ctx := context.Background()
	pool, err := Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// Every start runs the migrations, so a second run must succeed too.
	for range 2 {
		if err := Migrate(ctx, pool, migrations.FS); err != nil {
			t.Fatal(err)
		}
	}
}
