package penjadwalan_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

func setupConcurrent(t *testing.T) (penjadwalan.Layanan, *sql.DB) {
	t.Helper()
	l, d := setup(t)
	d.SetMaxOpenConns(20)
	d.SetMaxIdleConns(20)
	return l, d
}

func race(n int, f func(i int) error) []error {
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

func expectOneWinner(t *testing.T, round int, errs []error, want string) {
	t.Helper()
	ok := 0
	for _, err := range errs {
		switch errCode(err) {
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

const overlapQuery = `
SELECT 'ruang' AS jenis_irisan, a.kode_ruang AS kunci, a.id AS id_a, b.id AS id_b
FROM jadwal a
JOIN jadwal b ON a.kode_ruang = b.kode_ruang AND a.id < b.id AND a.rentang && b.rentang
WHERE a.status = 'terjadwal' AND b.status = 'terjadwal'
UNION ALL
SELECT 'penguji', a.kode_dosen, a.jadwal_id, b.jadwal_id
FROM panel_jadwal a
JOIN panel_jadwal b ON a.kode_dosen = b.kode_dosen AND a.jadwal_id < b.jadwal_id AND a.rentang && b.rentang
WHERE a.status = 'terjadwal' AND b.status = 'terjadwal'
UNION ALL
SELECT 'kelompok', a.kode_kelompok || '/' || a.jenis, a.id, b.id
FROM jadwal a
JOIN jadwal b ON a.kode_kelompok = b.kode_kelompok AND a.jenis = b.jenis AND a.id < b.id
WHERE a.status = 'terjadwal' AND b.status = 'terjadwal';`

func countOverlaps(t *testing.T, d *sql.DB) int {
	t.Helper()
	rows, err := d.Query(overlapQuery)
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

func expectNoOverlap(t *testing.T, d *sql.DB) {
	t.Helper()
	if n := countOverlaps(t, d); n != 0 {
		t.Fatalf("%d irisan ditemukan", n)
	}
}

func TestConcurrentRoomClash(t *testing.T) {
	l, d := setupConcurrent(t)
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := race(50, func(i int) error {
			_, err := l.Schedule(context.Background(), newInput(fmt.Sprintf("CP-2026-1-%02d", i+1), "IF-101", "09:00", "D01", "D02"))
			return err
		})
		expectOneWinner(t, round, errs, "BENTROK_RUANG")
		expectNoOverlap(t, d)
	}
}

func TestConcurrentExaminerClash(t *testing.T) {
	l, d := setupConcurrent(t)
	if _, err := d.Exec(`INSERT INTO ruang (kode, nama, kapasitas) SELECT 'R-' || i, 'Ruang ' || i, 12 FROM generate_series(1, 50) i`); err != nil {
		t.Fatal(err)
	}
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := race(50, func(i int) error {
			_, err := l.Schedule(context.Background(),
				newInput(fmt.Sprintf("CP-2026-1-%02d", i+1), fmt.Sprintf("R-%d", i+1), "09:00", "D01", "D02"))
			return err
		})
		expectOneWinner(t, round, errs, "BENTROK_PENGUJI")
		expectNoOverlap(t, d)
	}
}

func TestConcurrentGroupAlreadyScheduled(t *testing.T) {
	l, d := setupConcurrent(t)
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		errs := race(20, func(i int) error {
			b := newInput("CP-2026-1-01", "IF-101", "07:00", "D01", "D02")
			b.Mulai = b.Mulai.Add(time.Duration(i) * 30 * time.Minute)
			_, err := l.Schedule(context.Background(), b)
			return err
		})
		expectOneWinner(t, round, errs, "KELOMPOK_SUDAH_TERJADWAL")
		expectNoOverlap(t, d)
	}
}

func TestConcurrentMove(t *testing.T) {
	l, d := setupConcurrent(t)
	u := penjadwalan.JadwalUbah{KodeRuang: ptr("IF-101"), Mulai: ptr(at("2026-12-14", "14:00"))}
	for round := range 20 {
		if _, err := d.Exec(`DELETE FROM jadwal`); err != nil {
			t.Fatal(err)
		}
		ids := []int64{
			mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02")).ID,
			mustSchedule(t, l, newInput("CP-2026-1-02", "IF-102", "11:00", "D01", "D02")).ID,
		}
		errs := race(len(ids), func(i int) error {
			_, err := l.Move(context.Background(), ids[i], u)
			return err
		})
		ok := 0
		for _, err := range errs {
			switch errCode(err) {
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
		expectNoOverlap(t, d)
	}
}

func TestConcurrentMoveSwap(t *testing.T) {
	l, d := setupConcurrent(t)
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
		a := mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
		b := mustSchedule(t, l, newInput("CP-2026-1-52", "IF-102", "10:00", "D04", "D05"))
		ids := []int64{a.ID, b.ID}
		ubah := []penjadwalan.JadwalUbah{
			{Mulai: ptr(at("2026-12-14", "10:00")), Panel: []string{"D01", "D05"}},
			{Mulai: ptr(at("2026-12-14", "09:00")), Panel: []string{"D04", "D02"}},
		}
		errs := race(len(ids), func(i int) error {
			_, err := l.Move(context.Background(), ids[i], ubah[i])
			return err
		})
		for _, err := range errs {
			if err != nil && errCode(err) != "BENTROK_PENGUJI" {
				t.Fatalf("round %d: %v", round, err)
			}
		}
		expectNoOverlap(t, d)
	}
}

func naiveInsert(d *sql.DB, kelompok string) error {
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

func TestNaiveVsConstraint(t *testing.T) {
	_, d := setupConcurrent(t)
	serbuNaif := func() int {
		errs := race(50, func(i int) error { return naiveInsert(d, fmt.Sprintf("CP-2026-1-%02d", i+1)) })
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
	expectNoOverlap(t, d)
	t.Logf("naif dengan constraint: 1/50 berhasil")

	if _, err := d.Exec(`DELETE FROM jadwal; ALTER TABLE jadwal DROP CONSTRAINT jadwal_bentrok_ruang`); err != nil {
		t.Fatal(err)
	}
	ok := serbuNaif()
	n := countOverlaps(t, d)
	if ok <= 1 || n == 0 {
		t.Fatalf("tanpa constraint: %d/50 berhasil, %d irisan; want >1 and >0", ok, n)
	}
	t.Logf("naif tanpa constraint: %d/50 berhasil, %d pasang irisan", ok, n)
}
