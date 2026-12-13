package clock_test

import (
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

func wib(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, clock.WIB)
	if err != nil {
		panic(err)
	}
	return t
}

func TestAlignedTo30(t *testing.T) {
	cases := map[string]bool{
		"2026-12-14 09:00:00": true,
		"2026-12-14 09:30:00": true,
		"2026-12-14 09:15:00": false,
		"2026-12-14 09:00:01": false,
	}
	for s, want := range cases {
		if got := clock.AlignedTo30(wib(s)); got != want {
			t.Errorf("AlignedTo30(%s) = %v, want %v", s, got, want)
		}
	}
	if clock.AlignedTo30(wib("2026-12-14 09:00:00").Add(time.Nanosecond)) {
		t.Error("nanoseconds must not be aligned")
	}
}

func TestCovers(t *testing.T) {
	k := clock.WorkHours{Start: 420, End: 1200}
	utc := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			panic(err)
		}
		return v
	}
	cases := []struct {
		name       string
		start, end time.Time
		want       bool
	}{
		{"full monday", wib("2026-12-14 07:00:00"), wib("2026-12-14 20:00:00"), true},
		{"saturday", wib("2026-12-19 09:00:00"), wib("2026-12-19 10:00:00"), false},
		{"past end", wib("2026-12-14 19:30:00"), wib("2026-12-14 20:30:00"), false},
		{"before start", wib("2026-12-14 06:30:00"), wib("2026-12-14 07:30:00"), false},
		{"crosses day", wib("2026-12-14 19:00:00"), wib("2026-12-15 08:00:00"), false},
		{"end seconds past", wib("2026-12-14 19:00:00"), wib("2026-12-14 20:00:30"), false},
		{"utc input", utc("2026-12-14T00:00:00+00:00"), utc("2026-12-14T01:00:00+00:00"), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := k.Covers(c.start, c.end); got != c.want {
				t.Fatalf("Covers = %v, want %v", got, c.want)
			}
		})
	}
}

func TestParseWorkHours(t *testing.T) {
	k, err := clock.ParseWorkHours("07:00", "20:00")
	if err != nil || k != (clock.WorkHours{Start: 420, End: 1200}) {
		t.Fatalf("got %+v, %v", k, err)
	}
	for _, c := range [][2]string{{"20:00", "07:00"}, {"07:15", "20:00"}, {"7", "20:00"}, {"07:00", "07:00"}, {"25:00", "26:00"}} {
		if _, err := clock.ParseWorkHours(c[0], c[1]); err == nil {
			t.Errorf("ParseWorkHours(%q, %q) should fail", c[0], c[1])
		}
	}
}

func TestNextWorkday(t *testing.T) {
	cases := []struct {
		now  time.Time
		want string
	}{
		{wib("2026-12-07 10:00:00"), "2026-12-08"},
		{wib("2026-12-10 23:59:59"), "2026-12-11"},
		{wib("2026-12-11 00:00:00"), "2026-12-14"},
		{wib("2026-12-12 12:00:00"), "2026-12-14"},
		{wib("2026-12-13 23:59:59"), "2026-12-14"},
		{time.Date(2026, 12, 11, 18, 0, 0, 0, time.UTC), "2026-12-14"},
		{time.Date(2026, 12, 13, 16, 59, 0, 0, time.UTC), "2026-12-14"},
	}
	for _, c := range cases {
		got := clock.NextWorkday(c.now)
		if got.Format("2006-01-02") != c.want || got.Location() != clock.WIB ||
			got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 {
			t.Errorf("NextWorkday(%s) = %s, want %s 00:00 WIB", c.now, got, c.want)
		}
	}
}
