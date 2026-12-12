package valueobject

import (
	"regexp"

	"github.com/shopspring/decimal"
)

// The shape the API contract gives Money, which also fits numeric(18,2).
var moneyShape = regexp.MustCompile(`^(0|[1-9][0-9]{0,15})(\.[0-9]{1,2})?$`)

// ParseMoney reads an amount of THB. It reports false unless the text is a decimal above
// zero with at most 2 places.
func ParseMoney(text string) (decimal.Decimal, bool) {
	if !moneyShape.MatchString(text) {
		return decimal.Decimal{}, false
	}
	amount, err := decimal.NewFromString(text)
	return amount, err == nil && amount.IsPositive()
}
