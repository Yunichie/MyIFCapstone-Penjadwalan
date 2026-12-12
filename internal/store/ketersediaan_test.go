package store_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/availability"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func wibTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func blok(from, to string) availability.Blok {
	return availability.Blok{Mulai: wibTime("2026-12-14T" + from + ":00+07:00"), Selesai: wibTime("2026-12-14T" + to + ":00+07:00")}
}

var errRollback = errors.New("rollback")

func replaceLecturer(t *testing.T, d *sql.DB, blocks ...availability.Blok) int64 {
	t.Helper()
	var usedBy int64
	err := store.InTx(context.Background(), d, func(tx *sql.Tx) error {
		var err error
		usedBy, err = store.ReplaceLecturerAvailability(context.Background(), tx, "D01", "proposal", blocks)
		if err == nil && usedBy != 0 {
			return errRollback
		}
		return err
	})
	if err != nil && !errors.Is(err, errRollback) {
		t.Fatal(err)
	}
	return usedBy
}

func lecturerBlocks(t *testing.T, d *sql.DB) []availability.Blok {
	t.Helper()
	got, err := store.GetLecturerAvailability(context.Background(), d, "D01", "proposal")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func sameBlocks(t *testing.T, got []availability.Blok, want ...availability.Blok) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range got {
		if !got[i].Mulai.Equal(want[i].Mulai) || !got[i].Selesai.Equal(want[i].Selesai) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestReplaceLecturerAvailability(t *testing.T) {
	d := testdb.Open(t, "store_ketersediaan")
	seedAccount(t, d)

	if id := replaceLecturer(t, d, blok("13:00", "14:00"), blok("08:00", "12:00")); id != 0 {
		t.Fatalf("usedBy = %d", id)
	}
	sameBlocks(t, lecturerBlocks(t, d), blok("08:00", "12:00"), blok("13:00", "14:00"))

	if id := replaceLecturer(t, d); id != 0 {
		t.Fatalf("usedBy = %d", id)
	}
	if got := lecturerBlocks(t, d); got == nil || len(got) != 0 {
		t.Fatalf("after clearing: %v", got)
	}
}

func TestReplaceLecturerAvailabilityInUse(t *testing.T) {
	d := testdb.Open(t, "store_ketersediaan_dipakai")
	seedAccount(t, d)
	replaceLecturer(t, d, blok("08:00", "12:00"))

	if _, err := d.Exec(`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', 'D01')`); err != nil {
		t.Fatal(err)
	}
	id := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)", "D01")

	if got := replaceLecturer(t, d, blok("10:00", "12:00")); got != id {
		t.Fatalf("usedBy = %d, want %d", got, id)
	}
	sameBlocks(t, lecturerBlocks(t, d), blok("08:00", "12:00"))

	if got := replaceLecturer(t, d, blok("09:00", "09:30")); got != 0 {
		t.Fatalf("exactly covering block: usedBy = %d", got)
	}

	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan'`); err != nil {
		t.Fatal(err)
	}
	if got := replaceLecturer(t, d); got != 0 {
		t.Fatalf("cancelled jadwal must not block: usedBy = %d", got)
	}
}

func replaceRoom(t *testing.T, d *sql.DB, kode string, blocks ...availability.Blok) (int64, error) {
	t.Helper()
	var usedBy int64
	err := store.InTx(context.Background(), d, func(tx *sql.Tx) error {
		var err error
		usedBy, err = store.ReplaceRoomAvailability(context.Background(), tx, kode, blocks)
		if err == nil && usedBy != 0 {
			return errRollback
		}
		return err
	})
	if errors.Is(err, errRollback) {
		err = nil
	}
	return usedBy, err
}

func roomBlocks(t *testing.T, d *sql.DB) []availability.Blok {
	t.Helper()
	got, err := store.GetRoomAvailability(context.Background(), d, "IF-101")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReplaceRoomAvailability(t *testing.T) {
	d := testdb.Open(t, "store_ketersediaan_ruang")
	seedAccount(t, d)

	if id, err := replaceRoom(t, d, "IF-101", blok("13:00", "14:00"), blok("08:00", "12:00")); id != 0 || err != nil {
		t.Fatalf("replace = %d, %v", id, err)
	}
	sameBlocks(t, roomBlocks(t, d), blok("08:00", "12:00"), blok("13:00", "14:00"))

	if _, err := replaceRoom(t, d, "R-404"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing room err = %v", err)
	}

	if _, err := d.Exec(`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', 'D01')`); err != nil {
		t.Fatal(err)
	}
	id := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)")

	if got, err := replaceRoom(t, d, "IF-101", blok("10:00", "12:00")); got != id || err != nil {
		t.Fatalf("uncovering a schedule = %d, %v; want %d", got, err, id)
	}
	sameBlocks(t, roomBlocks(t, d), blok("08:00", "12:00"), blok("13:00", "14:00"))

	if got, err := replaceRoom(t, d, "IF-101"); got != 0 || err != nil {
		t.Fatalf("clearing every block leaves the room unrestricted = %d, %v", got, err)
	}
	if got := roomBlocks(t, d); got == nil || len(got) != 0 {
		t.Fatalf("after clearing: %v", got)
	}
}

func replaceGroup(t *testing.T, d *sql.DB, kode string, blocks ...availability.Blok) (int64, error) {
	t.Helper()
	var usedBy int64
	err := store.InTx(context.Background(), d, func(tx *sql.Tx) error {
		var err error
		usedBy, err = store.ReplaceGroupAvailability(context.Background(), tx, kode, "proposal", blocks)
		if err == nil && usedBy != 0 {
			return errRollback
		}
		return err
	})
	if errors.Is(err, errRollback) {
		err = nil
	}
	return usedBy, err
}

func groupBlocks(t *testing.T, d *sql.DB) []availability.Blok {
	t.Helper()
	got, err := store.GetGroupAvailability(context.Background(), d, "CP-2026-1-01", "proposal")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func seedGroup(t *testing.T, d *sql.DB) {
	t.Helper()
	seedAccount(t, d)
	_, err := d.Exec(`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', 'D01');
		INSERT INTO anggota_kelompok (kode_kelompok, nrp) VALUES ('CP-2026-1-01', '5025231001')`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGroupOfStudent(t *testing.T) {
	d := testdb.Open(t, "store_kelompok_mahasiswa")
	seedGroup(t, d)

	if got, err := store.GroupOfStudent(context.Background(), d, "5025231001"); got != "CP-2026-1-01" || err != nil {
		t.Fatalf("member = %q, %v", got, err)
	}
	if _, err := store.GroupOfStudent(context.Background(), d, "5025231002"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("non-member err = %v", err)
	}
}

func TestReplaceGroupAvailability(t *testing.T) {
	d := testdb.Open(t, "store_ketersediaan_kelompok")
	seedGroup(t, d)

	if id, err := replaceGroup(t, d, "CP-2026-1-01", blok("13:00", "14:00"), blok("08:00", "12:00")); id != 0 || err != nil {
		t.Fatalf("replace = %d, %v", id, err)
	}
	sameBlocks(t, groupBlocks(t, d), blok("08:00", "12:00"), blok("13:00", "14:00"))

	if _, err := replaceGroup(t, d, "CP-2026-1-99"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing group err = %v", err)
	}

	id := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)")

	if got, err := replaceGroup(t, d, "CP-2026-1-01", blok("10:00", "12:00")); got != id || err != nil {
		t.Fatalf("uncovering a schedule = %d, %v; want %d", got, err, id)
	}
	sameBlocks(t, groupBlocks(t, d), blok("08:00", "12:00"), blok("13:00", "14:00"))

	if got, err := replaceGroup(t, d, "CP-2026-1-01"); got != 0 || err != nil {
		t.Fatalf("clearing every block leaves the group unrestricted = %d, %v", got, err)
	}

	replaceGroup(t, d, "CP-2026-1-01", blok("08:00", "12:00"))
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan'`); err != nil {
		t.Fatal(err)
	}
	if got, err := replaceGroup(t, d, "CP-2026-1-01", blok("10:00", "12:00")); got != 0 || err != nil {
		t.Fatalf("cancelled jadwal must not block = %d, %v", got, err)
	}
}

func TestReplaceGroupAvailabilityWaitsForScheduling(t *testing.T) {
	d := testdb.Open(t, "store_ketersediaan_kelompok_race")
	seedGroup(t, d)
	ctx := context.Background()

	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := store.GroupByCode(ctx, tx, "CP-2026-1-01"); err != nil {
		t.Fatal(err)
	}
	if ok, err := store.GroupAvailable(ctx, tx, "CP-2026-1-01", "proposal", wibTime("2026-12-14T09:00:00+07:00"), wibTime("2026-12-14T09:30:00+07:00")); !ok || err != nil {
		t.Fatalf("available = %v, %v", ok, err)
	}

	done := make(chan int64, 1)
	go func() {
		id, err := replaceGroup(t, d, "CP-2026-1-01", blok("13:00", "14:00"))
		if err != nil {
			t.Error(err)
		}
		done <- id
	}()
	time.Sleep(200 * time.Millisecond)

	id, _, err := store.InsertSchedule(ctx, tx, "CP-2026-1-01", "proposal", "IF-101", wibTime("2026-12-14T09:00:00+07:00"), wibTime("2026-12-14T09:30:00+07:00"))
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := <-done; got != id {
		t.Fatalf("usedBy = %d, want %d: availability replaced while a schedule was being checked", got, id)
	}
}
