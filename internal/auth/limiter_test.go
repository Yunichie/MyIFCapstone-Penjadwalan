package auth_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
)

type fakeClock struct{ t time.Time }

func (f *fakeClock) now() time.Time { return f.t }

func failN(l *auth.Limiter, key string, n int) {
	for range n {
		l.Fail(key)
	}
}

func TestLimiterAllowsFifthAttempt(t *testing.T) {
	c := &fakeClock{t0}
	l := auth.NewLimiter(c.now)
	failN(l, "a|1.1.1.1", 4)
	if _, ok := l.Check("a|1.1.1.1"); !ok {
		t.Fatal("5th attempt blocked")
	}
}

func TestLimiterBlocksSixthAttempt(t *testing.T) {
	c := &fakeClock{t0}
	l := auth.NewLimiter(c.now)
	failN(l, "a|1.1.1.1", 5)

	wait, ok := l.Check("a|1.1.1.1")
	if ok || wait != 15*time.Minute {
		t.Fatalf("Check = %v, %v; want blocked for 15m", wait, ok)
	}

	c.t = t0.Add(10*time.Minute + 500*time.Millisecond)
	if wait, ok := l.Check("a|1.1.1.1"); ok || wait != 5*time.Minute {
		t.Fatalf("Check = %v, %v; want 5m rounded up to the second", wait, ok)
	}

	if _, ok := l.Check("a|2.2.2.2"); !ok {
		t.Fatal("another IP is blocked")
	}

	c.t = t0.Add(15 * time.Minute)
	if _, ok := l.Check("a|1.1.1.1"); !ok {
		t.Fatal("still blocked after the window")
	}
}

func TestLimiterWindowStartsAtFirstFailure(t *testing.T) {
	c := &fakeClock{t0}
	l := auth.NewLimiter(c.now)
	failN(l, "k", 4)
	c.t = t0.Add(14 * time.Minute)
	l.Fail("k")
	if wait, ok := l.Check("k"); ok || wait != time.Minute {
		t.Fatalf("Check = %v, %v; want blocked for 1m", wait, ok)
	}
	c.t = t0.Add(16 * time.Minute)
	l.Fail("k")
	if _, ok := l.Check("k"); !ok {
		t.Fatal("a failure after the window must start a new window")
	}
}

func TestLimiterReset(t *testing.T) {
	l := auth.NewLimiter((&fakeClock{t0}).now)
	failN(l, "k", 5)
	l.Reset("k")
	if _, ok := l.Check("k"); !ok {
		t.Fatal("Reset did not unblock")
	}
}

func TestLimiterExpiresKeyBetweenSweeps(t *testing.T) {
	c := &fakeClock{t0}
	l := auth.NewLimiter(c.now)
	failN(l, "k", 5)
	c.t = t0.Add(15*time.Minute - 10*time.Second)
	for i := range 50 {
		l.Fail(fmt.Sprint("fresh", i))
	}
	c.t = t0.Add(15*time.Minute + 10*time.Second)
	if _, ok := l.Check("k"); !ok {
		t.Fatal("expired key still blocked")
	}
}
