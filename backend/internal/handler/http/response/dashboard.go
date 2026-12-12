package response

import (
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/usecase/month"
)

// PieSlice is a part of the spending of a Month.
type PieSlice struct {
	Kind string `json:"kind"`
	// Category is left out unless Kind is category.
	Category *Label  `json:"category,omitempty"`
	Amount   string  `json:"amount"`
	Percent  float64 `json:"percent"`
}

// MonthBar is one Month of the bar chart.
type MonthBar struct {
	Month    string `json:"month"`
	Income   string `json:"income"`
	Spending string `json:"spending"`
}

// Dashboard is the totals of a Month with its charts.
type Dashboard struct {
	Summary MonthSummary `json:"summary"`
	Pie     []PieSlice   `json:"pie"`
	Bars    []MonthBar   `json:"bars"`
}

// NewDashboard maps a Dashboard to its DTO.
func NewDashboard(d month.Dashboard) Dashboard {
	pie := make([]PieSlice, len(d.Pie))
	for i, s := range d.Pie {
		pie[i] = PieSlice{Kind: string(s.Kind), Amount: money.FromSatang(s.Satang).StringFixed(2), Percent: s.Percent}
		if s.CategoryID != "" {
			pie[i].Category = &Label{ID: s.CategoryID, Name: s.CategoryName}
		}
	}
	bars := make([]MonthBar, len(d.Bars))
	for i, b := range d.Bars {
		summary := NewMonthSummary(b.Month, b.Summary)
		bars[i] = MonthBar{Month: summary.Month, Income: summary.Income, Spending: summary.Spending}
	}
	return Dashboard{Summary: NewMonthSummary(d.Month, d.Summary), Pie: pie, Bars: bars}
}
