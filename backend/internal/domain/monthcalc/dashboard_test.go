package monthcalc

import "testing"

func TestPie(t *testing.T) {
	food := CategoryTotal{ID: "c1", Name: "Food", Satang: baht(100)}
	none := CategoryTotal{Satang: baht(100)}

	for name, tc := range map[string]struct {
		expenses []CategoryTotal
		want     []Slice
	}{
		"nothing spent": {},
		"both kinds": {[]CategoryTotal{food, none}, []Slice{
			{Kind: SliceCategory, CategoryID: "c1", CategoryName: "Food", Satang: baht(100), Percent: 50},
			{Kind: SliceUncategorized, Satang: baht(100), Percent: 50},
		}},
		"shares are rounded": {[]CategoryTotal{food, {Satang: baht(200)}}, []Slice{
			{Kind: SliceCategory, CategoryID: "c1", CategoryName: "Food", Satang: baht(100), Percent: 33.33},
			{Kind: SliceUncategorized, Satang: baht(200), Percent: 66.67},
		}},
	} {
		got := Pie(tc.expenses)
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
