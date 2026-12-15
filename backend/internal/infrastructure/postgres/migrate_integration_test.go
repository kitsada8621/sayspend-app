//go:build integration

package postgres

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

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

// Paid OccurrenceRecords become paid Expenses linked to their Occurrence and dated the first day
// of their Month; a record that holds only an actual amount is dropped.
func TestMigrationTurnsPaidOccurrenceRecordsIntoExpenses(t *testing.T) {
	ctx := context.Background()
	shared, err := Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer shared.Close()
	// rand.Text is letters and digits only, so it is safe in a statement.
	name := "test_" + strings.ToLower(rand.Text())
	if _, err := shared.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := shared.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	}()
	own, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	own.Path = "/" + name
	pool, err := Open(ctx, own.String())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	db := stdlib.OpenDBFromPool(pool)
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	const before, after = 13, 15
	if _, err := provider.UpTo(ctx, before); err != nil {
		t.Fatal(err)
	}

	var user, rent, loan string
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash, role, status) VALUES ('a@example.com', 'x', 'user', 'active') RETURNING id`).Scan(&user); err != nil {
		t.Fatal(err)
	}
	var category string
	if err := pool.QueryRow(ctx, `INSERT INTO categories (user_id, name) VALUES ($1, 'Home') RETURNING id`, user).Scan(&category); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO fixed_costs (user_id, name, installment_count, category_id) VALUES ($1, 'Rent', 10, $2) RETURNING id`, user, category).Scan(&rent); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO fixed_costs (user_id, name) VALUES ($1, 'Loan') RETURNING id`, user).Scan(&loan); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO fixed_cost_periods (fixed_cost_id, from_month) VALUES ($1, '2026-01-01'), ($2, '2026-01-01')`, rent, loan)
	exec(`INSERT INTO fixed_cost_versions (fixed_cost_id, effective_from, amount) VALUES ($1, '2026-01-01', 5000), ($1, '2026-03-01', 5200), ($2, '2026-01-01', 400)`, rent, loan)
	exec(`INSERT INTO fixed_cost_occurrences (fixed_cost_id, month, actual_amount, paid) VALUES
		($1, '2026-01-01', NULL, true),
		($1, '2026-02-01', 4999.5, true),
		($1, '2026-03-01', NULL, true),
		($1, '2026-04-01', 5300, false),
		($1, '2026-05-01', NULL, false),
		($2, '2026-01-01', NULL, true)`, rent, loan)

	if _, err := provider.UpTo(ctx, after); err != nil {
		t.Fatal(err)
	}

	rows, err := pool.Query(ctx, `SELECT occurrence_fixed_cost_id::text, occurrence_month::text, date::text, amount::text, paid,
			name, coalesce(category_id::text, '')
		FROM expenses ORDER BY occurrence_fixed_cost_id, occurrence_month`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var fixedCost, month, date, amount, name, categoryID string
		var paid bool
		err := row.Scan(&fixedCost, &month, &date, &amount, &paid, &name, &categoryID)
		return strings.Join([]string{name, month, date, amount, strconv.FormatBool(paid), strconv.FormatBool(categoryID != ""), strconv.FormatBool(fixedCost == rent)}, " "), err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	want := []string{
		"Loan 2026-01-01 2026-01-01 400.00 true false false",
		"Rent 2026-01-01 2026-01-01 5000.00 true true true",
		"Rent 2026-02-01 2026-02-01 4999.50 true true true",
		"Rent 2026-03-01 2026-03-01 5200.00 true true true",
	}
	if !slices.Equal(got, want) {
		t.Errorf("expenses = %q\nwant      %q", got, want)
	}
	// The table is gone, and so is a second Expense for one Occurrence.
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('fixed_cost_occurrences') IS NOT NULL`).Scan(&exists); err != nil || exists {
		t.Errorf("table kept: %v %v", exists, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO expenses (user_id, name, amount, date, occurrence_fixed_cost_id, occurrence_month)
		VALUES ($1, 'Again', 1, '2026-01-10', $2, '2026-01-01')`, user, rent); err == nil {
		t.Error("a second Expense recorded the same Occurrence")
	}
}
