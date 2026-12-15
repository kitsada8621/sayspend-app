// Package valueobject holds the immutable values of the domain.
package valueobject

import (
	"fmt"
	"time"
)

// Month is a calendar month in the app timezone.
type Month struct {
	Year  int
	Month time.Month
}

// String formats the month as YYYY-MM.
func (m Month) String() string {
	return fmt.Sprintf("%04d-%02d", m.Year, m.Month)
}

// Clock tells the current Month. The time source is injected so tests can pin it.
type Clock struct {
	now      func() time.Time
	location *time.Location
}

// NewClock returns a Clock that reads now in the given timezone.
func NewClock(now func() time.Time, location *time.Location) Clock {
	return Clock{now: now, location: location}
}

// CurrentMonth returns the Month that is running now.
func (c Clock) CurrentMonth() Month {
	year, month, _ := c.now().In(c.location).Date()
	return Month{Year: year, Month: month}
}

// ParseMonth reads a month written as YYYY-MM.
func ParseMonth(text string) (Month, bool) {
	parsed, err := time.Parse("2006-01", text)
	if err != nil || parsed.Year() < 1 {
		return Month{}, false
	}
	return Month{Year: parsed.Year(), Month: parsed.Month()}, true
}

// Days returns the first and the last day of the Month, each as midnight UTC.
func (m Month) Days() (first, last time.Time) {
	first = time.Date(m.Year, m.Month, 1, 0, 0, 0, 0, time.UTC)
	return first, first.AddDate(0, 1, -1)
}

// Before reports whether m comes earlier than other.
func (m Month) Before(other Month) bool {
	return m.Year < other.Year || (m.Year == other.Year && m.Month < other.Month)
}

// Previous is the Month before m.
func (m Month) Previous() Month {
	if m.Month == time.January {
		return Month{Year: m.Year - 1, Month: time.December}
	}
	return Month{Year: m.Year, Month: m.Month - 1}
}

// Location is the app timezone.
func (c Clock) Location() *time.Location {
	return c.location
}
