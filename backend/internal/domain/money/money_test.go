package money

import "testing"

func TestParse(t *testing.T) {
	for text, want := range map[string]string{
		"65": "65", "0.01": "0.01", "30000.50": "30000.5", "9999999999999999.99": "9999999999999999.99",
		"": "", "0": "", "-1": "", "1.005": "", ".5": "", "05": "", "1e3": "", " 1": "", "10000000000000000": "",
	} {
		got, ok := Parse(text)
		if ok != (want != "") || (ok && got.String() != want) {
			t.Errorf("Parse(%q) = %s, %v", text, got, ok)
		}
	}
}
