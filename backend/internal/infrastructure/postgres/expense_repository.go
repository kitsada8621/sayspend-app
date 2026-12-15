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
	c.id, c.name, p.id, p.name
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
	err := row.Scan(&e.ID, &e.Name, &e.Amount, &e.Date, &e.Paid, &e.Note, &e.CreatedAt, &e.UpdatedAt,
		&categoryID, &categoryName, &methodID, &methodName)
	e.Category, e.PaymentMethod = labelOf(categoryID, categoryName), labelOf(methodID, methodName)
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
