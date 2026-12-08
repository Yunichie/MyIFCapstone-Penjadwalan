package auth

import (
	"sync"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

const (
	maxFailures = 5
	window      = 15 * time.Minute
)

type attempts struct {
	count int
	start time.Time
}

// Limiter counts failed logins per key (identitas|ip) in a window that starts
// at the first failure; after maxFailures the key is blocked until it ends.
type Limiter struct {
	mu        sync.Mutex
	now       clock.Source
	entries   map[string]attempts
	lastSweep time.Time
}

func NewLimiter(now clock.Source) *Limiter {
	return &Limiter{now: now, entries: map[string]attempts{}}
}

func (l *Limiter) Check(key string) (wait time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, found := l.live(key)
	if !found || a.count < maxFailures {
		return 0, true
	}
	return ceilSecond(a.start.Add(window).Sub(l.now())), false
}

func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, found := l.live(key)
	if !found {
		a = attempts{start: l.now()}
	}
	a.count++
	l.entries[key] = a
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// live returns key's entry if its window is still open. It also sweeps every
// expired entry, at most once a minute, so the map cannot grow without bound.
func (l *Limiter) live(key string) (attempts, bool) {
	now := l.now()
	expired := func(a attempts) bool { return !now.Before(a.start.Add(window)) }
	if now.Sub(l.lastSweep) >= time.Minute {
		l.lastSweep = now
		for k, a := range l.entries {
			if expired(a) {
				delete(l.entries, k)
			}
		}
	}
	a, found := l.entries[key]
	if found && expired(a) {
		delete(l.entries, key)
		return attempts{}, false
	}
	return a, found
}

func ceilSecond(d time.Duration) time.Duration {
	if r := d % time.Second; r > 0 {
		return d - r + time.Second
	}
	return d
}
