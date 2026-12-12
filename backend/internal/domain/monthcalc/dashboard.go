package monthcalc

import "math/big"

// CategoryTotal is what the Expenses of one Category add up to in a Month, in satang. An empty
// ID stands for the Expenses without a Category.
type CategoryTotal struct {
	ID     string
	Name   string
	Satang *big.Int
}

// SliceKind tells what a slice of the spending pie stands for.
type SliceKind string

// The kinds of slice, named as the API names them.
const (
	SliceCategory      SliceKind = "category"
	SliceUncategorized SliceKind = "uncategorized"
	SliceFixedCost     SliceKind = "fixedCost"
)

// Slice is a part of the spending of a Month.
type Slice struct {
	Kind         SliceKind
	CategoryID   string
	CategoryName string
	Satang       *big.Int
	// Percent is the share of the spending, rounded to 2 places.
	Percent float64
}

// Pie splits the spending of a Month: one slice per total of expenses, in their order, then
// one for fixedCost when there is any. The slices add up to the spending.
func Pie(expenses []CategoryTotal, fixedCost *big.Int) []Slice {
	slices := make([]Slice, 0, len(expenses)+1)
	for _, e := range expenses {
		kind := SliceCategory
		if e.ID == "" {
			kind = SliceUncategorized
		}
		slices = append(slices, Slice{Kind: kind, CategoryID: e.ID, CategoryName: e.Name, Satang: e.Satang})
	}
	if fixedCost.Sign() > 0 {
		slices = append(slices, Slice{Kind: SliceFixedCost, Satang: fixedCost})
	}

	spending := new(big.Int)
	for _, s := range slices {
		spending.Add(spending, s.Satang)
	}
	for i := range slices {
		// Every slice is above zero, so spending is too. The share is counted in hundredths of
		// a percent, rounding half up.
		hundredths := new(big.Int).Mul(slices[i].Satang, big.NewInt(2*100*100))
		hundredths.Add(hundredths, spending).Quo(hundredths, new(big.Int).Lsh(spending, 1))
		slices[i].Percent = float64(hundredths.Int64()) / 100
	}
	return slices
}
