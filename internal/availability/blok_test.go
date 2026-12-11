package availability_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/availability"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

var (
	hours  = clock.WorkHours{Start: 7 * 60, End: 20 * 60}
	window = &availability.Window{Start: day("2026-12-14"), End: day("2026-12-18")}
)

func day(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func wib(date, from, to string) availability.Blok {
	return availability.Blok{Mulai: at(date + "T" + from + ":00+07:00"), Selesai: at(date + "T" + to + ":00+07:00")}
}

func normalize(t *testing.T, in ...availability.Blok) []availability.Blok {
	t.Helper()
	out, detail := availability.Normalize(in, hours, window)
	if detail != nil {
		t.Fatalf("detail = %v", detail)
	}
	return out
}

func sameBlocks(t *testing.T, got, want []availability.Blok) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range got {
		if !got[i].Mulai.Equal(want[i].Mulai) || !got[i].Selesai.Equal(want[i].Selesai) || got[i].Mulai.Location() != clock.WIB {
			t.Fatalf("block %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestNormalizeMergesAdjacent(t *testing.T) {
	got := normalize(t, wib("2026-12-14", "08:00", "09:00"), wib("2026-12-14", "09:00", "10:00"))
	sameBlocks(t, got, []availability.Blok{wib("2026-12-14", "08:00", "10:00")})
}

func TestNormalizeMergesOverlapping(t *testing.T) {
	got := normalize(t, wib("2026-12-14", "08:00", "10:00"), wib("2026-12-14", "09:00", "11:00"), wib("2026-12-14", "09:30", "10:00"))
	sameBlocks(t, got, []availability.Blok{wib("2026-12-14", "08:00", "11:00")})
}

func TestNormalizeSorts(t *testing.T) {
	got := normalize(t, wib("2026-12-15", "08:00", "09:00"), wib("2026-12-14", "13:00", "14:00"), wib("2026-12-14", "08:00", "09:00"))
	sameBlocks(t, got, []availability.Blok{
		wib("2026-12-14", "08:00", "09:00"), wib("2026-12-14", "13:00", "14:00"), wib("2026-12-15", "08:00", "09:00"),
	})
}

func TestNormalizeConvertsToWIB(t *testing.T) {
	got := normalize(t, availability.Blok{Mulai: at("2026-12-14T01:00:00Z"), Selesai: at("2026-12-14T02:00:00Z")})
	sameBlocks(t, got, []availability.Blok{wib("2026-12-14", "08:00", "09:00")})
}

func TestNormalizeEmpty(t *testing.T) {
	got, detail := availability.Normalize([]availability.Blok{}, hours, window)
	if detail != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, detail)
	}
}

func TestNormalizeWithoutWindow(t *testing.T) {
	got, detail := availability.Normalize([]availability.Blok{wib("2027-03-01", "08:00", "09:00")}, hours, nil)
	if detail != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, detail)
	}
}

func TestNormalizeRejects(t *testing.T) {
	cases := []struct {
		name string
		blok availability.Blok
		key  string
		msg  string
	}{
		{"selesai sebelum mulai", wib("2026-12-14", "09:00", "09:00"), "blok[1]", "selesai harus setelah mulai"},
		{"menit 15 mulai", wib("2026-12-14", "09:15", "10:00"), "blok[1].mulai", "harus pada menit :00 atau :30"},
		{"menit 15 selesai", wib("2026-12-14", "09:00", "10:15"), "blok[1].selesai", "harus pada menit :00 atau :30"},
		{"sabtu", wib("2026-12-19", "08:00", "09:00"), "blok[1]", "harus di dalam jam kerja Senin–Jumat"},
		{"sebelum jam kerja", wib("2026-12-14", "06:30", "07:30"), "blok[1]", "harus di dalam jam kerja Senin–Jumat"},
		{"setelah jam kerja", wib("2026-12-14", "19:30", "20:30"), "blok[1]", "harus di dalam jam kerja Senin–Jumat"},
		{"lintas hari", availability.Blok{Mulai: at("2026-12-14T19:00:00+07:00"), Selesai: at("2026-12-15T08:00:00+07:00")}, "blok[1]", "harus di dalam jam kerja Senin–Jumat"},
		{"di luar jendela", wib("2026-12-21", "08:00", "09:00"), "blok[1]", "di luar jendela tanggal jenis sidang"},
		{"sebelum jendela", wib("2026-12-11", "08:00", "09:00"), "blok[1]", "di luar jendela tanggal jenis sidang"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, detail := availability.Normalize([]availability.Blok{wib("2026-12-14", "08:00", "09:00"), c.blok}, hours, window)
			if got != nil || !reflect.DeepEqual(detail, map[string]string{c.key: c.msg}) {
				t.Fatalf("got %v, detail %v", got, detail)
			}
		})
	}
}

func TestNormalizeLastWindowDayIsIncluded(t *testing.T) {
	got := normalize(t, wib("2026-12-18", "19:00", "20:00"))
	sameBlocks(t, got, []availability.Blok{wib("2026-12-18", "19:00", "20:00")})
}

func TestBlokJSONInWIB(t *testing.T) {
	b, err := availability.Blok{Mulai: at("2026-12-14T01:00:00Z"), Selesai: at("2026-12-14T02:00:00Z")}.MarshalJSON()
	if err != nil || string(b) != `{"mulai":"2026-12-14T08:00:00+07:00","selesai":"2026-12-14T09:00:00+07:00"}` {
		t.Fatalf("got %s, %v", b, err)
	}
}
