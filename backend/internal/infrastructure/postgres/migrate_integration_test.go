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

// Deleting a User must erase everything they own, so every reference has to cascade.
func TestEveryReferenceToAUserCascades(t *testing.T) {
	ctx := context.Background()
	pool, err := Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}

	var kept []string
	err = pool.QueryRow(ctx, `SELECT coalesce(array_agg(conname::text), '{}') FROM pg_constraint
		WHERE contype = 'f' AND confrelid = 'users'::regclass AND confdeltype <> 'c'`).Scan(&kept)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) > 0 {
		t.Errorf("these foreign keys do not cascade: %v", kept)
	}
}
