package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/month"
)

const foreignKeyViolation = "23503"

// ExpenseRepository stores Expenses.
type ExpenseRepository struct {
	pool querier
}

// NewExpenseRepository returns a repository of Expenses on pool.
func NewExpenseRepository(pool *pgxpool.Pool) *ExpenseRepository {
	return &ExpenseRepository{pool: pool}
}

const selectExpenses = `SELECT e.id, e.name, e.amount, e.date, e.paid, coalesce(e.note, ''), e.created_at, e.updated_at,
	c.id, c.name, p.id, p.name, e.occurrence_fixed_cost_id, e.occurrence_month
	FROM expenses e
	LEFT JOIN categories c ON c.id = e.category_id
	LEFT JOIN payment_methods p ON p.id = e.payment_method_id
	WHERE `

// List returns a page of a User's Expenses. See expense.Repository.
func (r *ExpenseRepository) List(ctx context.Context, userID string, filter expense.Filter, offset, limit int) ([]entity.Expense, int, decimal.Decimal, error) {
	where, args := filterExpenses(userID, filter)

	var count int
	var amount decimal.Decimal
	err := r.pool.QueryRow(ctx, "SELECT count(*), coalesce(sum(e.amount), 0) FROM expenses e WHERE "+where, args...).Scan(&count, &amount)
	if err != nil {
		return nil, 0, decimal.Decimal{}, err
	}

	next := len(args)
	rows, err := r.pool.Query(ctx,
		selectExpenses+where+" ORDER BY e.date DESC, e.created_at DESC, e.id LIMIT $"+strconv.Itoa(next+1)+" OFFSET $"+strconv.Itoa(next+2),
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, decimal.Decimal{}, err
	}
	expenses, err := pgx.CollectRows(rows, scanExpense)
	if err != nil {
		return nil, 0, decimal.Decimal{}, err
	}
	return expenses, count, amount, nil
}

// filterExpenses builds the condition. Only fixed text goes into it: every value is a parameter.
func filterExpenses(userID string, filter expense.Filter) (string, []any) {
	conditions := []string{"e.user_id = $1"}
	args := []any{userID}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, condition+" $"+strconv.Itoa(len(args)))
	}
	label := func(column string, wanted expense.LabelFilter) {
		if len(wanted.IDs) == 0 {
			if wanted.None {
				conditions = append(conditions, column+" IS NULL")
			}
			return
		}
		args = append(args, wanted.IDs)
		condition := column + " = ANY($" + strconv.Itoa(len(args)) + "::uuid[])"
		if wanted.None {
			condition = "(" + condition + " OR " + column + " IS NULL)"
		}
		conditions = append(conditions, condition)
	}
	if !filter.From.IsZero() {
		add("e.date >=", filter.From)
	}
	if !filter.To.IsZero() {
		add("e.date <=", filter.To)
	}
	label("e.category_id", filter.Category)
	label("e.payment_method_id", filter.PaymentMethod)
	if filter.Paid != nil {
		add("e.paid =", *filter.Paid)
	}
	return strings.Join(conditions, " AND "), args
}

// Find returns one Expense of a User. See expense.Repository.
func (r *ExpenseRepository) Find(ctx context.Context, userID, id string) (entity.Expense, bool, error) {
	rows, err := r.pool.Query(ctx, selectExpenses+"e.id = $1 AND e.user_id = $2", id, userID)
	if err != nil {
		return entity.Expense{}, false, err
	}
	found, err := pgx.CollectExactlyOneRow(rows, scanExpense)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Expense{}, false, nil
	}
	if err != nil {
		return entity.Expense{}, false, err
	}
	return found, true, nil
}

func scanExpense(row pgx.CollectableRow) (entity.Expense, error) {
	var e entity.Expense
	var categoryID, categoryName, methodID, methodName *string
	var fixedCostID *string
	var occurrenceMonth *time.Time
	err := row.Scan(&e.ID, &e.Name, &e.Amount, &e.Date, &e.Paid, &e.Note, &e.CreatedAt, &e.UpdatedAt,
		&categoryID, &categoryName, &methodID, &methodName, &fixedCostID, &occurrenceMonth)
	e.Category, e.PaymentMethod = labelOf(categoryID, categoryName), labelOf(methodID, methodName)
	if fixedCostID != nil && occurrenceMonth != nil {
		e.Occurrence = &entity.OccurrenceRef{FixedCostID: *fixedCostID, Month: monthOf(*occurrenceMonth)}
	}
	return e, err
}

// Create inserts an Expense. See expense.Repository.
func (r *ExpenseRepository) Create(ctx context.Context, userID string, in expense.Input) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `INSERT INTO expenses (user_id, name, amount, date, category_id, payment_method_id, paid, note)
		VALUES ($1, $2, $3, $4, nullif($5, '')::uuid, nullif($6, '')::uuid, $7, nullif($8, '')) RETURNING id`,
		userID, in.Name, in.Amount, in.Date, in.CategoryID, in.PaymentMethodID, in.Paid, in.Note).Scan(&id)
	if err != nil {
		return "", labelError(err)
	}
	return id, nil
}

// Update replaces a User's Expense. See expense.Repository.
func (r *ExpenseRepository) Update(ctx context.Context, userID, id string, in expense.Input) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE expenses SET name = $3, amount = $4, date = $5, category_id = nullif($6, '')::uuid,
		payment_method_id = nullif($7, '')::uuid, paid = $8, note = nullif($9, ''), updated_at = now()
		WHERE id = $1 AND user_id = $2`,
		id, userID, in.Name, in.Amount, in.Date, in.CategoryID, in.PaymentMethodID, in.Paid, in.Note)
	if err != nil {
		return false, labelError(err)
	}
	return tag.RowsAffected() == 1, nil
}

// Delete removes a User's Expense. See expense.Repository.
func (r *ExpenseRepository) Delete(ctx context.Context, userID, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, "DELETE FROM expenses WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// RecordOccurrences creates the Expenses of Occurrences of a User's Fixed Costs. See expense.Repository.
func (r *ExpenseRepository) RecordOccurrences(ctx context.Context, userID string, m valueobject.Month, date time.Time,
	ids []string, plan func([]monthcalc.FixedCost) ([]expense.OccurrenceExpense, error)) ([]entity.Expense, bool, error) {
	var created []entity.Expense
	found := true
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// In the order of id, so that two recordings that share Fixed Costs cannot wait on each other.
		rows, err := tx.Query(ctx, "SELECT id FROM fixed_costs WHERE id = ANY($1::uuid[]) AND user_id = $2 ORDER BY id FOR UPDATE", ids, userID)
		if err != nil {
			return err
		}
		locked, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if len(locked) != len(distinct(ids)) {
			found = false
			return nil
		}
		months, err := fixedCostsInMonths(ctx, tx, userID, []valueobject.Month{m}, ids)
		if err != nil {
			return err
		}
		planned, err := plan(months[m])
		if err != nil {
			return err
		}

		month, _ := m.Days()
		batch := &pgx.Batch{}
		for _, p := range planned {
			batch.Queue(`INSERT INTO expenses (user_id, name, amount, date, category_id, payment_method_id, paid, note,
					occurrence_fixed_cost_id, occurrence_month)
				SELECT $1, f.name, $3, $4, f.category_id, f.payment_method_id, $5, nullif($6, ''), f.id, $7
				FROM fixed_costs f WHERE f.id = $2 AND f.user_id = $1 RETURNING id`,
				userID, p.FixedCostID, p.Amount, date, p.Paid, p.Note, month)
		}
		results := tx.SendBatch(ctx, batch)
		createdIDs := make([]string, len(planned))
		for i := range planned {
			if err := results.QueryRow().Scan(&createdIDs[i]); err != nil {
				_ = results.Close()
				return err
			}
		}
		if err := results.Close(); err != nil {
			return err
		}

		rows, err = tx.Query(ctx, selectExpenses+"e.id = ANY($1::uuid[]) AND e.user_id = $2", createdIDs, userID)
		if err != nil {
			return err
		}
		byID, err := pgx.CollectRows(rows, scanExpense)
		if err != nil {
			return err
		}
		index := make(map[string]entity.Expense, len(byID))
		for _, e := range byID {
			index[e.ID] = e
		}
		created = make([]entity.Expense, len(createdIDs))
		for i, id := range createdIDs {
			created[i] = index[id]
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return created, found, nil
}

// distinct returns the values of ids, each once.
func distinct(ids []string) map[string]struct{} {
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}

func labelError(err error) error {
	var failure *pgconn.PgError
	if errors.As(err, &failure) && failure.Code == foreignKeyViolation {
		switch failure.ConstraintName {
		case "expenses_category_fkey", "fixed_costs_category_fkey":
			return domain.ErrUnknownCategory
		case "expenses_payment_method_fkey", "fixed_costs_payment_method_fkey":
			return domain.ErrUnknownPaymentMethod
		}
	}
	return err
}

// ByCategory adds up a User's Expenses of a range of days per Month and Category. See
// month.Expenses.
func (r *ExpenseRepository) ByCategory(ctx context.Context, userID string, from, to time.Time) ([]month.Spent, error) {
	rows, err := r.pool.Query(ctx, `SELECT date_trunc('month', e.date::timestamp)::date, coalesce(c.id::text, ''), coalesce(c.name, ''), sum(e.amount)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id AND c.user_id = e.user_id
		WHERE e.user_id = $1 AND e.date >= $2 AND e.date <= $3
		GROUP BY 1, c.id, c.name
		ORDER BY 1, c.name NULLS LAST, c.id`, userID, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (month.Spent, error) {
		var s month.Spent
		var first time.Time
		err := row.Scan(&first, &s.CategoryID, &s.CategoryName, &s.Amount)
		s.Month = monthOf(first)
		return s, err
	})
}
