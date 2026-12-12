package auth

import (
	"sync"
	"time"
)

const (
	maxFailedLogins = 5
	lockoutWindow   = 15 * time.Minute
)

// lockout counts login attempts per email. It lives in memory: the app runs as one process.
type lockout struct {
	mu      sync.Mutex
	entries map[string]attempts
	swept   time.Time
}

type attempts struct {
	count int
	// expires ends the counting window, or the lock once count reaches the maximum.
	expires time.Time
}

// attempt counts a login before the password is checked, so that parallel guesses cannot
// slip through. It returns how long to wait when the email is locked.
func (l *lockout) attempt(email string, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)

	entry := l.entries[email]
	if !now.Before(entry.expires) {
		entry = attempts{expires: now.Add(lockoutWindow)}
	}
	if entry.count >= maxFailedLogins {
		return entry.expires.Sub(now), false
	}
	entry.count++
	if entry.count == maxFailedLogins {
		entry.expires = now.Add(lockoutWindow)
	}
	l.entries[email] = entry
	return 0, true
}

func (l *lockout) reset(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, email)
}

// sweep drops expired entries once per window, which bounds the memory. The caller holds the lock.
func (l *lockout) sweep(now time.Time) {
	if now.Sub(l.swept) < lockoutWindow {
		return
	}
	l.swept = now
	for email, entry := range l.entries {
		if !now.Before(entry.expires) {
			delete(l.entries, email)
		}
	}
}
