package valueobject

import (
	"testing"
	"time"
)

func TestClockCurrentMonthUsesTheAppTimezone(t *testing.T) {
	bangkok, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{"still January in Bangkok", time.Date(2026, 1, 31, 16, 59, 0, 0, time.UTC), "2026-01"},
		{"already February in Bangkok", time.Date(2026, 1, 31, 17, 0, 0, 0, time.UTC), "2026-02"},
		{"already next year in Bangkok", time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC), "2027-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := NewClock(func() time.Time { return tt.now }, bangkok)

			if got := clock.CurrentMonth().String(); got != tt.want {
				t.Errorf("CurrentMonth() = %s, want %s", got, tt.want)
			}
		})
	}
}
