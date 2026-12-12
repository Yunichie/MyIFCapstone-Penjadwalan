package store_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func TestListSchedules(t *testing.T) {
	d := testdb.Open(t, "jadwal_kalender")
	ctx := context.Background()
	if _, err := d.Exec(fixtureJadwalSaya); err != nil {
		t.Fatal(err)
	}

	c := addSchedule(t, d, "CP-2026-1-01", "akhir", "IF-101", "[2026-12-14 08:00+07, 2026-12-14 09:00+07)", "D03")
	b := addSchedule(t, d, "CP-2026-1-02", "proposal", "IF-101", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)", "D02")
	a := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-102", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)", "D01")
	// 06:30 WIB on the 15th is 23:30 UTC on the 14th: it must count as the 15th.
	dd := addSchedule(t, d, "CP-2026-1-02", "akhir", "IF-101", "[2026-12-15 06:30+07, 2026-12-15 07:30+07)", "D02")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, dd); err != nil {
		t.Fatal(err)
	}

	wib := time.FixedZone("WIB", 7*3600)
	hari := func(day int) (sql.NullTime, sql.NullTime) {
		dari := time.Date(2026, 12, day, 0, 0, 0, 0, wib)
		return sql.NullTime{Time: dari, Valid: true}, sql.NullTime{Time: dari.AddDate(0, 0, 1), Valid: true}
	}
	d14, s14 := hari(14)
	d15, s15 := hari(15)

	cases := []struct {
		nama          string
		f             store.FilterJadwal
		page, perPage int
		want          []int64
		total         int
	}{
		{"tanpa saringan, urut mulai lalu ruang", store.FilterJadwal{}, 1, 20, []int64{c, b, a, dd}, 4},
		{"per hari WIB", store.FilterJadwal{Dari: d14, Sampai: s14}, 1, 20, []int64{c, b, a}, 3},
		{"batas hari memakai WIB, bukan UTC", store.FilterJadwal{Dari: d15, Sampai: s15}, 1, 20, []int64{dd}, 1},
		{"per ruang", store.FilterJadwal{KodeRuang: "IF-101"}, 1, 20, []int64{c, b, dd}, 3},
		{"hari dan ruang", store.FilterJadwal{KodeRuang: "IF-101", Dari: d14, Sampai: s14}, 1, 20, []int64{c, b}, 2},
		{"jenis proposal", store.FilterJadwal{Jenis: "proposal"}, 1, 20, []int64{b, a}, 2},
		{"status dibatalkan", store.FilterJadwal{Status: "dibatalkan"}, 1, 20, []int64{dd}, 1},
		{"status terjadwal", store.FilterJadwal{Status: "terjadwal"}, 1, 20, []int64{c, b, a}, 3},
		{"halaman kedua", store.FilterJadwal{}, 2, 2, []int64{a, dd}, 4},
		{"halaman melewati data", store.FilterJadwal{}, 3, 2, []int64{}, 4},
		{"ruang tidak dikenal", store.FilterJadwal{KodeRuang: "R-999"}, 1, 20, []int64{}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			got, total, err := store.ListSchedules(ctx, d, tc.f, tc.page, tc.perPage)
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || ids(got) != fmt.Sprint(tc.want) || total != tc.total {
				t.Fatalf("got %v total %d (nil=%v), want %v total %d", ids(got), total, got == nil, tc.want, tc.total)
			}
		})
	}
}
