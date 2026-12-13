package store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

// Groups 03–05 exist so one group never holds two scheduled sessions of the same jenis.
const fixturePengingat = fixtureJadwalSaya + `
INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES
  ('CP-2026-1-03', 'Kelompok Tiga', 'D01'),
  ('CP-2026-1-04', 'Kelompok Empat', 'D01'),
  ('CP-2026-1-05', 'Kelompok Lima', 'D01');`

func TestReminders(t *testing.T) {
	d := testdb.Open(t, "pengingat")
	ctx := context.Background()
	if _, err := d.Exec(fixturePengingat); err != nil {
		t.Fatal(err)
	}

	wib := time.FixedZone("WIB", 7*3600)
	selasa := time.Date(2026, 12, 8, 0, 0, 0, 0, wib)
	rabu := selasa.AddDate(0, 0, 1)

	awalHari := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-08 00:00+07, 2026-12-08 00:30+07)", "D01", "D02")
	pagi := addSchedule(t, d, "CP-2026-1-02", "proposal", "IF-102", "[2026-12-08 09:00+07, 2026-12-08 09:30+07)", "D02", "D03")
	siang := addSchedule(t, d, "CP-2026-1-05", "proposal", "IF-101", "[2026-12-08 10:00+07, 2026-12-08 10:30+07)", "D03")
	lewatTengahMalam := addSchedule(t, d, "CP-2026-1-01", "akhir", "IF-101", "[2026-12-08 23:30+07, 2026-12-09 00:30+07)", "D01", "D03")
	addSchedule(t, d, "CP-2026-1-03", "proposal", "IF-102", "[2026-12-07 23:30+07, 2026-12-08 00:30+07)", "D03") // mulai hari sebelumnya
	besok := addSchedule(t, d, "CP-2026-1-04", "proposal", "IF-102", "[2026-12-09 00:00+07, 2026-12-09 00:30+07)", "D02")
	batal := addSchedule(t, d, "CP-2026-1-02", "akhir", "IF-102", "[2026-12-08 13:00+07, 2026-12-08 14:00+07)", "D01", "D02")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, batal); err != nil {
		t.Fatal(err)
	}

	dosen := []struct {
		nama, kode   string
		dari, sampai time.Time
		want         []int64
	}{
		{"D01: batas bawah inklusif, yang dibatalkan tidak muncul", "D01", selasa, rabu, []int64{awalHari, lewatTengahMalam}},
		{"D02: batas atas eksklusif", "D02", selasa, rabu, []int64{awalHari, pagi}},
		{"D03: urut menurut mulai, yang mulai kemarin tidak muncul", "D03", selasa, rabu, []int64{pagi, siang, lewatTengahMalam}},
		{"D02 hari berikutnya", "D02", rabu, rabu.AddDate(0, 0, 1), []int64{besok}},
		{"dosen tanpa jadwal", "D99", selasa, rabu, []int64{}},
	}
	for _, c := range dosen {
		t.Run(c.nama, func(t *testing.T) {
			got, err := store.LecturerReminders(ctx, d, c.kode, c.dari, c.sampai)
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || ids(got) != fmt.Sprint(c.want) {
				t.Fatalf("got %v (nil=%v), want %v", ids(got), got == nil, c.want)
			}
		})
	}

	mhs := []struct {
		nama, nrp string
		want      []int64
	}{
		{"mahasiswa kelompok 1", "5025000001", []int64{awalHari, lewatTengahMalam}},
		{"mahasiswa kelompok 2, yang dibatalkan tidak muncul", "5025000002", []int64{pagi}},
		{"mahasiswa tanpa kelompok", "5025000003", []int64{}},
	}
	for _, c := range mhs {
		t.Run(c.nama, func(t *testing.T) {
			got, err := store.StudentReminders(ctx, d, c.nrp, selasa, rabu)
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || ids(got) != fmt.Sprint(c.want) {
				t.Fatalf("got %v (nil=%v), want %v", ids(got), got == nil, c.want)
			}
		})
	}

	t.Run("isi baris", func(t *testing.T) {
		got, err := store.StudentReminders(ctx, d, "5025000002", selasa, rabu)
		if err != nil || len(got) != 1 {
			t.Fatalf("got %v, %v", got, err)
		}
		b := got[0]
		if b.ID != pagi || b.KodeKelompok != "CP-2026-1-02" || b.NamaKelompok != "Kelompok Dua" ||
			b.Jenis != "proposal" || b.KodeRuang != "IF-102" || b.Status != "terjadwal" ||
			!b.Mulai.Equal(time.Date(2026, 12, 8, 9, 0, 0, 0, wib)) ||
			!b.Selesai.Equal(time.Date(2026, 12, 8, 9, 30, 0, 0, wib)) ||
			fmt.Sprint(b.Panel) != "[D02 D03]" {
			t.Fatalf("got %+v", b)
		}
	})
}
