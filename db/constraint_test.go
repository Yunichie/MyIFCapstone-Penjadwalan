package db

import (
	"fmt"
	"sync"
	"testing"
)

const (
	g1 = "CP-2026-1-01"
	g2 = "CP-2026-1-02"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestRoomClash(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00")))
	expectErr(t, insertSchedule(d, g2, "proposal", "IF-101", slot("09:30", "10:30")), "23P01", "jadwal_bentrok_ruang")
}

func TestAdjacentSlotsAllowed(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "09:30")))
	must(t, insertSchedule(d, g2, "proposal", "IF-101", slot("09:30", "10:00")))
}

func TestCancelledScheduleFreesRoom(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00")))
	_, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan'`)
	must(t, err)
	must(t, insertSchedule(d, g2, "proposal", "IF-101", slot("09:00", "10:00")))
}

func TestExaminerClash(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00"), "D01"))
	expectErr(t, insertSchedule(d, g2, "proposal", "IF-102", slot("09:30", "10:30"), "D01"), "23P01", "panel_bentrok_penguji")
}

func TestCancelCascadesToPanel(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00"), "D01"))
	_, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan'`)
	must(t, err)

	if n := count(t, d, `SELECT count(*) FROM panel_jadwal WHERE status = 'dibatalkan'`); n != 1 {
		t.Fatalf("panel dibatalkan = %d, want 1", n)
	}
	must(t, insertSchedule(d, g2, "proposal", "IF-102", slot("09:00", "10:00"), "D01"))
}

func TestMoveToBusyExaminer(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00"), "D01"))
	must(t, insertSchedule(d, g2, "proposal", "IF-102", slot("10:00", "11:00"), "D01"))

	_, err := d.Exec(`UPDATE jadwal SET rentang = $1 WHERE kode_kelompok = $2`, slot("10:00", "11:00"), g1)
	expectErr(t, err, "23P01", "panel_bentrok_penguji")

	if n := count(t, d, `SELECT count(*) FROM jadwal WHERE kode_kelompok = $1 AND rentang = $2::tstzrange`, g1, slot("09:00", "10:00")); n != 1 {
		t.Fatal("jadwal asal berubah setelah pemindahan gagal")
	}
}

func TestOneSchedulePerType(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00")))
	expectErr(t, insertSchedule(d, g1, "proposal", "IF-102", slot("13:00", "14:00")), "23505", "jadwal_satu_per_jenis")
	must(t, insertSchedule(d, g1, "akhir", "IF-102", slot("13:00", "14:00")))
}

func TestPanelRangeMustMatchSchedule(t *testing.T) {
	d := migratedDB(t)
	must(t, insertSchedule(d, g1, "proposal", "IF-101", slot("09:00", "10:00")))
	_, err := d.Exec(`INSERT INTO panel_jadwal (jadwal_id, kode_dosen, rentang, status) SELECT id, 'D01', $1, status FROM jadwal`, slot("13:00", "14:00"))
	expectErr(t, err, "23503", "")
}

func TestOverlappingAvailabilityRejected(t *testing.T) {
	d := migratedDB(t)
	q := `INSERT INTO ketersediaan_dosen (kode_dosen, jenis, rentang) VALUES ('D01', 'proposal', $1)`
	_, err := d.Exec(q, slot("09:00", "10:00"))
	must(t, err)
	_, err = d.Exec(q, slot("09:30", "10:30"))
	expectErr(t, err, "23P01", "ketersediaan_dosen_tumpang")
}

func TestInvalidFormatRejected(t *testing.T) {
	d := migratedDB(t)
	cases := map[string]string{
		"nrp 9 digit":         `INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('123456789', 'mahasiswa', 'A', 'a@contoh.test', 'x')`,
		"kode mitra":          `INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('MTR-1', 'mitra', 'A', 'a@contoh.test', 'x')`,
		"durasi bukan 30":     `UPDATE jenis_sidang SET durasi_menit = 45 WHERE kode = 'proposal'`,
		"kode kelompok":       `INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-26-1-01', 'A', 'D01')`,
		"rentang tutup kanan": `INSERT INTO ketersediaan_ruang (kode_ruang, rentang) VALUES ('IF-101', '[2026-12-14 09:00+07, 2026-12-14 10:00+07]')`,
	}
	for name, q := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := d.Exec(q)
			expectErr(t, err, "23514", "")
		})
	}
}

func TestConcurrentRoomClashInsert(t *testing.T) {
	d := migratedDB(t)
	const n = 50

	for round := range 20 {
		_, err := d.Exec(`DELETE FROM jadwal`)
		must(t, err)

		start := make(chan struct{})
		errs := make([]error, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				kelompok := fmt.Sprintf("CP-2026-1-%02d", i+1)
				errs[i] = insertSchedule(d, kelompok, "proposal", "IF-101", slot("09:00", "10:00"))
			}()
		}
		close(start)
		wg.Wait()

		ok := 0
		for _, err := range errs {
			if err == nil {
				ok++
				continue
			}
			if code, c := pgErr(err); code != "23P01" || c != "jadwal_bentrok_ruang" {
				t.Fatalf("round %d: unexpected error %v", round, err)
			}
		}
		if ok != 1 {
			t.Fatalf("round %d: %d inserts succeeded, want 1", round, ok)
		}
	}
}
