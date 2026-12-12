package monthcalc

import (
	"math/big"
	"slices"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Period is a run of Months in which something is Active.
type Period struct {
	From valueobject.Month
	// To is the last Month of the run, or nil while it is open.
	To *valueobject.Month
}

// Version is an amount that applies from a Month until the next Version.
type Version struct {
	From   valueobject.Month
	Satang *big.Int
}

// Recurring is what an Income keeps month by month. Every change is made in the current
// Month, so that past Months never change.
type Recurring struct {
	// Periods are in order and never overlap. Only the last one can be open.
	Periods []Period
	// Versions are in order of From.
	Versions []Version
}

// ActiveIn reports whether it counts in m.
func (r *Recurring) ActiveIn(m valueobject.Month) bool {
	return slices.ContainsFunc(r.Periods, func(p Period) bool {
		return !m.Before(p.From) && (p.To == nil || !p.To.Before(m))
	})
}

// AmountAt is the amount in effect in m, in satang. It is zero before the first Version.
func (r *Recurring) AmountAt(m valueobject.Month) *big.Int {
	for _, v := range slices.Backward(r.Versions) {
		if !m.Before(v.From) {
			return v.Satang
		}
	}
	return new(big.Int)
}

// SetAmount makes satang the amount from current on.
func (r *Recurring) SetAmount(current valueobject.Month, satang *big.Int) {
	if r.AmountAt(current).Cmp(satang) == 0 {
		return
	}
	if last := len(r.Versions) - 1; last >= 0 && r.Versions[last].From == current {
		r.Versions[last].Satang = satang
		return
	}
	r.Versions = append(r.Versions, Version{From: current, Satang: satang})
}

// TurnOn makes it count from current on.
func (r *Recurring) TurnOn(current valueobject.Month) {
	if last := len(r.Periods) - 1; last >= 0 && r.Periods[last].To == nil {
		return
	}
	// A period that reaches current was closed in this Month: the latest action wins.
	if last := len(r.Periods) - 1; last >= 0 && !r.Periods[last].To.Before(current.Previous()) {
		r.Periods[last].To = nil
		return
	}
	r.Periods = append(r.Periods, Period{From: current})
}

// TurnOff stops it from counting in current and after, which is the rule of an Income.
func (r *Recurring) TurnOff(current valueobject.Month) {
	last := len(r.Periods) - 1
	if last < 0 || r.Periods[last].To != nil {
		return
	}
	end := current.Previous()
	// It began in this Month, so it never counted.
	if end.Before(r.Periods[last].From) {
		r.Periods = r.Periods[:last]
		return
	}
	r.Periods[last].To = &end
}

// TurnOffAfter stops it from counting after current, which is the rule of a Fixed Cost.
func (r *Recurring) TurnOffAfter(current valueobject.Month) {
	if r.IsOn() {
		r.Periods[len(r.Periods)-1].To = &current
	}
}

// IsOn reports whether it is switched on: it counts from here on until turned off.
func (r *Recurring) IsOn() bool {
	last := len(r.Periods) - 1
	return last >= 0 && r.Periods[last].To == nil
}

// Occurrences returns the estimated amount of each of fixedCosts that appears in m.
func Occurrences(m valueobject.Month, fixedCosts []*Recurring) []*big.Int {
	var amounts []*big.Int
	for _, fixedCost := range fixedCosts {
		if fixedCost.ActiveIn(m) {
			amounts = append(amounts, fixedCost.AmountAt(m))
		}
	}
	return amounts
}
