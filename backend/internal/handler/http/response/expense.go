package response

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Expense is an Expense as the API shows it.
type Expense struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Amount        string         `json:"amount"`
	Date          string         `json:"date"`
	Category      *Label         `json:"category,omitempty"`
	PaymentMethod *Label         `json:"paymentMethod,omitempty"`
	Paid          bool           `json:"paid"`
	Occurrence    *OccurrenceRef `json:"occurrence,omitempty"`
	Note          string         `json:"note,omitempty"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

// OccurrenceRef is the Occurrence an Expense records.
type OccurrenceRef struct {
	FixedCostID string `json:"fixedCostId"`
	Month       string `json:"month"`
}

// NewExpense maps an Expense to its DTO.
func NewExpense(e entity.Expense) Expense {
	dto := Expense{
		ID:            e.ID,
		Name:          e.Name,
		Amount:        e.Amount.StringFixed(2),
		Date:          e.Date.Format(time.DateOnly),
		Category:      NewOptionalLabel(e.Category),
		PaymentMethod: NewOptionalLabel(e.PaymentMethod),
		Paid:          e.Paid,
		Note:          e.Note,
		CreatedAt:     e.CreatedAt.UTC(),
		UpdatedAt:     e.UpdatedAt.UTC(),
	}
	if e.Occurrence != nil {
		dto.Occurrence = &OccurrenceRef{FixedCostID: e.Occurrence.FixedCostID, Month: e.Occurrence.Month.String()}
	}
	return dto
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
