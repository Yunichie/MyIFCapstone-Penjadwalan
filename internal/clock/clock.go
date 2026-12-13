package clock

import (
	"fmt"
	"time"
)

var WIB = time.FixedZone("WIB", 7*3600)

type Source func() time.Time

var Real Source = time.Now

// WorkHours holds minutes since 00:00 WIB.
type WorkHours struct{ Start, End int }

func ParseWorkHours(start, end string) (WorkHours, error) {
	s, err := parseHHMM(start)
	if err != nil {
		return WorkHours{}, err
	}
	e, err := parseHHMM(end)
	if err != nil {
		return WorkHours{}, err
	}
	if s >= e {
		return WorkHours{}, fmt.Errorf("start %s must be before end %s", start, end)
	}
	return WorkHours{Start: s, End: e}, nil
}

func parseHHMM(v string) (int, error) {
	t, err := time.Parse("15:04", v)
	if err != nil {
		return 0, fmt.Errorf("%q is not HH:MM", v)
	}
	if t.Minute()%30 != 0 {
		return 0, fmt.Errorf("%q must fall on :00 or :30", v)
	}
	return t.Hour()*60 + t.Minute(), nil
}

func AlignedTo30(t time.Time) bool {
	return t.Minute()%30 == 0 && t.Second() == 0 && t.Nanosecond() == 0
}

func (k WorkHours) Covers(start, end time.Time) bool {
	s, e := start.In(WIB), end.In(WIB)
	if wd := s.Weekday(); wd == time.Saturday || wd == time.Sunday {
		return false
	}
	day := time.Date(s.Year(), s.Month(), s.Day(), 0, 0, 0, 0, WIB)
	open := day.Add(time.Duration(k.Start) * time.Minute)
	closed := day.Add(time.Duration(k.End) * time.Minute)
	return !s.Before(open) && !e.After(closed) && s.Before(e)
}

// NextWorkday returns 00:00 WIB of the first Monday–Friday after now's WIB date
func NextWorkday(now time.Time) time.Time {
	n := now.In(WIB)
	day := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, WIB).AddDate(0, 0, 1)
	for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		day = day.AddDate(0, 0, 1)
	}
	return day
}
