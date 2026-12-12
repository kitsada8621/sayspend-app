package monthcalc

import (
	"math/big"
	"testing"
)

func TestPie(t *testing.T) {
	food := CategoryTotal{ID: "c1", Name: "Food", Satang: baht(100)}
	none := CategoryTotal{Satang: baht(100)}

	for name, tc := range map[string]struct {
		expenses  []CategoryTotal
		fixedCost *big.Int
		want      []Slice
	}{
		"nothing spent": {fixedCost: new(big.Int)},
		"every kind": {[]CategoryTotal{food, none}, baht(100), []Slice{
			{Kind: SliceCategory, CategoryID: "c1", CategoryName: "Food", Satang: baht(100), Percent: 33.33},
			{Kind: SliceUncategorized, Satang: baht(100), Percent: 33.33},
			{Kind: SliceFixedCost, Satang: baht(100), Percent: 33.33},
		}},
		"no fixed cost": {[]CategoryTotal{food, {Satang: baht(200)}}, new(big.Int), []Slice{
			{Kind: SliceCategory, CategoryID: "c1", CategoryName: "Food", Satang: baht(100), Percent: 33.33},
			{Kind: SliceUncategorized, Satang: baht(200), Percent: 66.67},
		}},
	} {
		got := Pie(tc.expenses, tc.fixedCost)
		if len(got) != len(tc.want) {
			t.Errorf("%s: %+v", name, got)
			continue
		}
		for i, want := range tc.want {
			g := got[i]
			if g.Kind != want.Kind || g.CategoryID != want.CategoryID || g.CategoryName != want.CategoryName ||
				g.Satang.Cmp(want.Satang) != 0 || g.Percent != want.Percent {
				t.Errorf("%s slice %d: %+v, want %+v", name, i, g, want)
			}
		}
	}
}
