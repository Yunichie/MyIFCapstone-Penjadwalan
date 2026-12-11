package availability

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

type Blok struct {
	Mulai   time.Time `json:"mulai"`
	Selesai time.Time `json:"selesai"`
}

func (b Blok) MarshalJSON() ([]byte, error) {
	type plain Blok
	return json.Marshal(plain{Mulai: b.Mulai.In(clock.WIB), Selesai: b.Selesai.In(clock.WIB)})
}

type Window struct{ Start, End time.Time }

func (w Window) contains(b Blok) bool {
	open := time.Date(w.Start.Year(), w.Start.Month(), w.Start.Day(), 0, 0, 0, 0, clock.WIB)
	closed := time.Date(w.End.Year(), w.End.Month(), w.End.Day()+1, 0, 0, 0, 0, clock.WIB)
	return !b.Mulai.Before(open) && !b.Selesai.After(closed)
}

func Normalize(blok []Blok, hours clock.WorkHours, window *Window) ([]Blok, map[string]string) {
	detail := map[string]string{}
	for i, b := range blok {
		key := fmt.Sprintf("blok[%d]", i)
		switch {
		case !b.Mulai.Before(b.Selesai):
			detail[key] = "selesai harus setelah mulai"
		case !clock.AlignedTo30(b.Mulai):
			detail[key+".mulai"] = "harus pada menit :00 atau :30"
		case !clock.AlignedTo30(b.Selesai):
			detail[key+".selesai"] = "harus pada menit :00 atau :30"
		case !hours.Covers(b.Mulai, b.Selesai):
			detail[key] = "harus di dalam jam kerja Senin–Jumat"
		case window != nil && !window.contains(b):
			detail[key] = "di luar jendela tanggal jenis sidang"
		}
	}
	if len(detail) > 0 {
		return nil, detail
	}

	sorted := make([]Blok, len(blok))
	for i, b := range blok {
		sorted[i] = Blok{Mulai: b.Mulai.In(clock.WIB), Selesai: b.Selesai.In(clock.WIB)}
	}
	slices.SortFunc(sorted, func(a, b Blok) int { return a.Mulai.Compare(b.Mulai) })
	merged := []Blok{}
	for _, b := range sorted {
		if n := len(merged); n > 0 && !b.Mulai.After(merged[n-1].Selesai) {
			if b.Selesai.After(merged[n-1].Selesai) {
				merged[n-1].Selesai = b.Selesai
			}
			continue
		}
		merged = append(merged, b)
	}
	return merged, nil
}
