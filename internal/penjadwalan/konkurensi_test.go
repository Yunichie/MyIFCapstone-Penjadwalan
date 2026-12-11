package penjadwalan_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
)

func serbu(n int, f func(i int) error) []error {
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			errs[i] = f(i)
		})
	}
	close(start)
	wg.Wait()
	return errs
}

func hitung(t *testing.T, round int, errs []error, want string) {
	t.Helper()
	ok := 0
	for _, err := range errs {
		switch kode(err) {
		case "":
			ok++
		case want:
		default:
			t.Fatalf("round %d: unexpected error %v", round, err)
		}
	}
	if ok != 1 {
		t.Fatalf("round %d: %d succeeded, want 1", round, ok)
	}
}

func TestJadwalkanKonkuren(t *testing.T) {
	l, d := setup(t)
	d.SetMaxOpenConns(50)
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := serbu(50, func(i int) error {
			_, err := l.Jadwalkan(context.Background(), baru(fmt.Sprintf("CP-2026-1-%02d", i+1), "IF-101", "09:00", "D01", "D02"))
			return err
		})
		hitung(t, round, errs, "BENTROK_RUANG")
	}
}

func TestPindahkanKonkuren(t *testing.T) {
	l, d := setup(t)
	d.SetMaxOpenConns(50)
	u := penjadwalan.JadwalUbah{KodeRuang: ptr("IF-101"), Mulai: ptr(jam("2026-12-14", "14:00"))}
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		ids := []int64{
			jadwalkan(t, l, baru("CP-2026-1-01", "IF-101", "09:00", "D01", "D02")).ID,
			jadwalkan(t, l, baru("CP-2026-1-02", "IF-102", "11:00", "D01", "D02")).ID,
		}
		errs := serbu(len(ids), func(i int) error {
			_, err := l.Pindahkan(context.Background(), ids[i], u)
			return err
		})
		ok := 0
		for _, err := range errs {
			switch kode(err) {
			case "":
				ok++
			case "BENTROK_RUANG", "BENTROK_PENGUJI":
			default:
				t.Fatalf("round %d: %v", round, err)
			}
		}
		if ok != 1 {
			t.Fatalf("round %d: %d moves succeeded, want 1", round, ok)
		}
	}
}

func TestPindahkanTukarKonkuren(t *testing.T) {
	l, d := setup(t)
	d.SetMaxOpenConns(50)
	_, err := d.Exec(`
		INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('D05', 'dosen', 'Dosen Lima', 'd05@contoh.test', 'x');
		INSERT INTO ketersediaan_dosen (kode_dosen, jenis, rentang) VALUES ('D05', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)');
		INSERT INTO kelompok VALUES ('CP-2026-1-52', 'Kelompok 52', 'D04');`)
	if err != nil {
		t.Fatal(err)
	}
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		a := jadwalkan(t, l, baru("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
		b := jadwalkan(t, l, baru("CP-2026-1-52", "IF-102", "10:00", "D04", "D05"))
		ids := []int64{a.ID, b.ID}
		ubah := []penjadwalan.JadwalUbah{
			{Mulai: ptr(jam("2026-12-14", "10:00")), Panel: []string{"D01", "D05"}},
			{Mulai: ptr(jam("2026-12-14", "09:00")), Panel: []string{"D04", "D02"}},
		}
		errs := serbu(len(ids), func(i int) error {
			_, err := l.Pindahkan(context.Background(), ids[i], ubah[i])
			return err
		})
		for _, err := range errs {
			if err != nil && kode(err) != "BENTROK_PENGUJI" {
				t.Fatalf("round %d: %v", round, err)
			}
		}
	}
}
