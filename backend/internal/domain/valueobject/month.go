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
