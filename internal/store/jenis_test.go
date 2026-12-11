package store_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func date(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func TestJenisSidang(t *testing.T) {
	d := testdb.Open(t, "store_jenis")
	ctx := context.Background()

	list, err := store.ListJenisSidang(ctx, d)
	if err != nil || len(list) != 2 || list[0].Kode != "proposal" || list[1].Kode != "akhir" {
		t.Fatalf("ListJenisSidang = %+v, %v", list, err)
	}

	want := store.JenisSidangRecord{Kode: "proposal", JendelaMulai: date("2026-12-07"), JendelaSelesai: date("2026-12-18"), DurasiMenit: 60, PanelMin: 1, PanelMaks: 2}
	if err := store.UpdateJenisSidang(ctx, d, want); err != nil {
		t.Fatal(err)
	}
	tx, _ := d.Begin()
	defer tx.Rollback()
	got, err := store.LockJenisSidang(ctx, tx, "proposal")
	if err != nil || got.Kode != want.Kode || !got.JendelaMulai.Equal(want.JendelaMulai) || !got.JendelaSelesai.Equal(want.JendelaSelesai) ||
		got.DurasiMenit != 60 || got.PanelMin != 1 || got.PanelMaks != 2 {
		t.Fatalf("LockJenisSidang = %+v, %v", got, err)
	}
	if _, err := store.LockJenisSidang(ctx, tx, "semifinal"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing err = %v", err)
	}
}

func TestHasActiveSchedules(t *testing.T) {
	d := testdb.Open(t, "store_jenis_jadwal")
	ctx := context.Background()
	_, err := d.Exec(`
		INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('D01', 'dosen', 'D', 'd@contoh.test', 'h');
		INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', 'D01');
		INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang, status) VALUES
		  ('CP-2026-1-01', 'proposal', 'IF-101', tstzrange('2026-12-14 09:00+07', '2026-12-14 09:30+07', '[)'), 'dibatalkan');`)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := store.HasActiveSchedules(ctx, d, "proposal"); err != nil || ok {
		t.Fatalf("cancelled only = %v, %v", ok, err)
	}
	if _, err := d.Exec(`UPDATE jadwal SET status = 'terjadwal'`); err != nil {
		t.Fatal(err)
	}
	if ok, _ := store.HasActiveSchedules(ctx, d, "proposal"); !ok {
		t.Fatal("scheduled jadwal not found")
	}
	if ok, _ := store.HasActiveSchedules(ctx, d, "akhir"); ok {
		t.Fatal("other jenis must not count")
	}
}
