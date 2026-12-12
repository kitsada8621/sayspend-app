package response

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Expense is an Expense as the API shows it.
type Expense struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Amount        string    `json:"amount"`
	Date          string    `json:"date"`
	Category      *Label    `json:"category,omitempty"`
	PaymentMethod *Label    `json:"paymentMethod,omitempty"`
	Paid          bool      `json:"paid"`
	Note          string    `json:"note,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// NewExpense maps an Expense to its DTO.
func NewExpense(e entity.Expense) Expense {
	label := func(l *entity.Label) *Label {
		if l == nil {
			return nil
		}
		mapped := NewLabel(*l)
		return &mapped
	}
	return Expense{
		ID:            e.ID,
		Name:          e.Name,
		Amount:        e.Amount.StringFixed(2),
		Date:          e.Date.Format(time.DateOnly),
		Category:      label(e.Category),
		PaymentMethod: label(e.PaymentMethod),
		Paid:          e.Paid,
		Note:          e.Note,
		CreatedAt:     e.CreatedAt.UTC(),
		UpdatedAt:     e.UpdatedAt.UTC(),
	}
}

// expensePageMeta adds to the page what all the filtered Expenses add up to.
type expensePageMeta struct {
	PageMeta
	TotalAmount string `json:"totalAmount"`
}

// ExpensePage writes a 200 envelope for one page of Expenses.
func ExpensePage(c fiber.Ctx, items []Expense, page, pageSize, totalItems int, totalAmount decimal.Decimal) error {
	meta := expensePageMeta{PageMeta: pageMeta(page, pageSize, totalItems), TotalAmount: totalAmount.StringFixed(2)}
	return success(c, fiber.StatusOK, codeSuccess, items, meta)
}
