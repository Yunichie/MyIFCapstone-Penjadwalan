package penjadwalan_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

func setupKonkuren(t *testing.T) (penjadwalan.Layanan, *sql.DB) {
	t.Helper()
	l, d := setup(t)
	d.SetMaxOpenConns(20)
	d.SetMaxIdleConns(20)
	return l, d
}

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

func irisan(t *testing.T, d *sql.DB) int {
	t.Helper()
	q, err := os.ReadFile("../../docs/bukti-tanpa-irisan.sql")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := d.Query(string(q))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var jenis, kunci string
		var a, b int64
		if err := rows.Scan(&jenis, &kunci, &a, &b); err != nil {
			t.Fatal(err)
		}
		t.Logf("irisan %s %s: jadwal %d dan %d", jenis, kunci, a, b)
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return n
}

func tanpaIrisan(t *testing.T, d *sql.DB) {
	t.Helper()
	if n := irisan(t, d); n != 0 {
		t.Fatalf("%d irisan ditemukan", n)
	}
}

func TestJadwalkanKonkuren(t *testing.T) {
	l, d := setupKonkuren(t)
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := serbu(50, func(i int) error {
			_, err := l.Jadwalkan(context.Background(), baru(fmt.Sprintf("CP-2026-1-%02d", i+1), "IF-101", "09:00", "D01", "D02"))
			return err
		})
		hitung(t, round, errs, "BENTROK_RUANG")
		tanpaIrisan(t, d)
	}
}

func TestBentrokPengujiKonkuren(t *testing.T) {
	l, d := setupKonkuren(t)
	if _, err := d.Exec(`INSERT INTO ruang (kode, nama, kapasitas) SELECT 'R-' || i, 'Ruang ' || i, 12 FROM generate_series(1, 50) i`); err != nil {
		t.Fatal(err)
	}
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := serbu(50, func(i int) error {
			_, err := l.Jadwalkan(context.Background(),
				baru(fmt.Sprintf("CP-2026-1-%02d", i+1), fmt.Sprintf("R-%d", i+1), "09:00", "D01", "D02"))
			return err
		})
		hitung(t, round, errs, "BENTROK_PENGUJI")
		tanpaIrisan(t, d)
	}
}

func TestKelompokSudahTerjadwalKonkuren(t *testing.T) {
	l, d := setupKonkuren(t)
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := serbu(20, func(i int) error {
			b := baru("CP-2026-1-01", "IF-101", "07:00", "D01", "D02")
			b.Mulai = b.Mulai.Add(time.Duration(i) * 30 * time.Minute)
			_, err := l.Jadwalkan(context.Background(), b)
			return err
		})
		hitung(t, round, errs, "KELOMPOK_SUDAH_TERJADWAL")
		tanpaIrisan(t, d)
	}
}

func TestPindahkanKonkuren(t *testing.T) {
	l, d := setupKonkuren(t)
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
		tanpaIrisan(t, d)
	}
}

func TestPindahkanTukarKonkuren(t *testing.T) {
	l, d := setupKonkuren(t)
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
		tanpaIrisan(t, d)
	}
}

func naif(d *sql.DB, kelompok string) error {
	return store.InTx(context.Background(), d, func(tx *sql.Tx) error {
		var n int
		err := tx.QueryRow(`SELECT count(*) FROM jadwal WHERE kode_ruang = 'IF-101' AND status = 'terjadwal'
		                    AND rentang && tstzrange('2026-12-14 09:00+07', '2026-12-14 09:30+07')`).Scan(&n)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`SELECT pg_sleep(0.05)`); err != nil {
			return err
		}
		if n > 0 {
			return errors.New("BENTROK_RUANG")
		}
		_, err = tx.Exec(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang)
		                  VALUES ($1, 'proposal', 'IF-101', tstzrange('2026-12-14 09:00+07', '2026-12-14 09:30+07'))`, kelompok)
		return err
	})
}

func TestNaifVsConstraint(t *testing.T) {
	_, d := setupKonkuren(t)
	serbuNaif := func() int {
		errs := serbu(50, func(i int) error { return naif(d, fmt.Sprintf("CP-2026-1-%02d", i+1)) })
		ok := 0
		for _, err := range errs {
			if err == nil {
				ok++
			}
		}
		return ok
	}

	if ok := serbuNaif(); ok != 1 {
		t.Fatalf("dengan constraint: %d/50 berhasil, want 1", ok)
	}
	tanpaIrisan(t, d)
	t.Logf("naif dengan constraint: 1/50 berhasil")

	if _, err := d.Exec(`DELETE FROM jadwal; ALTER TABLE jadwal DROP CONSTRAINT jadwal_bentrok_ruang`); err != nil {
		t.Fatal(err)
	}
	ok := serbuNaif()
	n := irisan(t, d)
	if ok <= 1 || n == 0 {
		t.Fatalf("tanpa constraint: %d/50 berhasil, %d irisan; want >1 and >0", ok, n)
	}
	t.Logf("naif tanpa constraint: %d/50 berhasil, %d pasang irisan", ok, n)
}
