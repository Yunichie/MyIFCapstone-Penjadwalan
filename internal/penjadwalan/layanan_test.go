package penjadwalan_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

const fixtures = `
INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
  ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'x'),
  ('D02', 'dosen', 'Dosen Dua', 'd02@contoh.test', 'x'),
  ('D03', 'dosen', 'Dosen Tiga', 'd03@contoh.test', 'x'),
  ('D04', 'dosen', 'Dosen Empat', 'd04@contoh.test', 'x'),
  ('5025000001', 'mahasiswa', 'Mahasiswa Satu', 'm1@contoh.test', 'x'),
  ('5025000002', 'mahasiswa', 'Mahasiswa Dua', 'm2@contoh.test', 'x');
INSERT INTO kelompok (kode_kelompok, nama, pembimbing)
  SELECT format('CP-2026-1-%s', lpad(i::text, 2, '0')), 'Kelompok ' || i, 'D01' FROM generate_series(1, 51) i;
INSERT INTO anggota_kelompok VALUES ('CP-2026-1-01', '5025000001'), ('CP-2026-1-01', '5025000002');
INSERT INTO ketersediaan_dosen (kode_dosen, jenis, rentang) VALUES
  ('D01', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)'),
  ('D02', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)'),
  ('D04', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)');
INSERT INTO ruang (kode, nama, kapasitas, aktif) VALUES
  ('KECIL', 'Ruang Kecil', 3, true),
  ('TERBATAS', 'Ruang Terbatas', 12, true),
  ('MATI', 'Ruang Mati', 12, false);
INSERT INTO ketersediaan_ruang (kode_ruang, rentang) VALUES ('TERBATAS', '[2026-12-14 07:00+07, 2026-12-14 09:00+07)');
INSERT INTO ketersediaan_kelompok (kode_kelompok, jenis, rentang) VALUES
  ('CP-2026-1-51', 'proposal', '[2026-12-14 13:00+07, 2026-12-14 14:00+07)');`

func setup(t *testing.T) (penjadwalan.Layanan, *sql.DB) {
	t.Helper()
	d := testdb.Open(t, "penjadwalan")
	if _, err := d.Exec(fixtures); err != nil {
		t.Fatal(err)
	}
	return penjadwalan.Layanan{DB: d, Jam: clock.WorkHours{Start: 7 * 60, End: 20 * 60}}, d
}

func at(tanggal, hhmm string) time.Time {
	t, err := time.Parse("2006-01-02 15:04 -0700", tanggal+" "+hhmm+" +0700")
	if err != nil {
		panic(err)
	}
	return t
}

func newInput(kelompok, ruang, mulai string, panel ...string) penjadwalan.JadwalBaru {
	return penjadwalan.JadwalBaru{
		KodeKelompok: kelompok,
		Jenis:        "proposal",
		KodeRuang:    ruang,
		Mulai:        at("2026-12-14", mulai),
		Panel:        panel,
	}
}

func errCode(err error) string {
	if e, ok := apperr.As(err); ok {
		return e.Code
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

func TestSchedule(t *testing.T) {
	l, d := setup(t)
	j, err := l.Schedule(context.Background(), newInput("CP-2026-1-01", "IF-101", "09:00", "D02", "D01"))
	if err != nil {
		t.Fatal(err)
	}
	if j.ID == 0 || j.NamaKelompok != "Kelompok 1" || j.Status != "terjadwal" ||
		!j.Selesai.Equal(at("2026-12-14", "09:30")) || fmt.Sprint(j.Panel) != "[D01 D02]" {
		t.Fatalf("got %+v", j)
	}
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM panel_jadwal WHERE jadwal_id = $1`, j.ID).Scan(&n); err != nil || n != 2 {
		t.Fatalf("panel rows = %d, err %v", n, err)
	}
}

func TestScheduleRejected(t *testing.T) {
	l, _ := setup(t)
	luarJendela := newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02")
	luarJendela.Mulai = at("2026-12-21", "09:00")
	cases := []struct {
		name string
		b    penjadwalan.JadwalBaru
		want string
	}{
		{"kelompok kosong", newInput("", "IF-101", "09:00", "D01", "D02"), "VALIDASI_GAGAL"},
		{"menit tidak rata", newInput("CP-2026-1-01", "IF-101", "09:15", "D01", "D02"), "VALIDASI_GAGAL"},
		{"dosen ganda", newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D01"), "VALIDASI_GAGAL"},
		{"luar jendela", luarJendela, "VALIDASI_GAGAL"},
		{"luar jam kerja", newInput("CP-2026-1-01", "IF-101", "06:30", "D01", "D02"), "VALIDASI_GAGAL"},
		{"panel kurang", newInput("CP-2026-1-01", "IF-101", "09:00", "D01"), "VALIDASI_GAGAL"},
		{"tanpa pembimbing", newInput("CP-2026-1-01", "IF-101", "09:00", "D02", "D03"), "VALIDASI_GAGAL"},
		{"bukan dosen", newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "5025000001"), "VALIDASI_GAGAL"},
		{"kelompok tidak ada", newInput("CP-2026-1-99", "IF-101", "09:00", "D01", "D02"), "TIDAK_DITEMUKAN"},
		{"ruang tidak ada", newInput("CP-2026-1-01", "X-1", "09:00", "D01", "D02"), "TIDAK_DITEMUKAN"},
		{"kapasitas", newInput("CP-2026-1-01", "KECIL", "09:00", "D01", "D02"), "KAPASITAS_RUANG_KURANG"},
		{"ruang nonaktif", newInput("CP-2026-1-01", "MATI", "09:00", "D01", "D02"), "RUANG_TIDAK_TERSEDIA"},
		{"ruang di luar blok", newInput("CP-2026-1-01", "TERBATAS", "09:00", "D01", "D02"), "RUANG_TIDAK_TERSEDIA"},
		{"kelompok di luar blok", newInput("CP-2026-1-51", "IF-101", "09:00", "D01", "D02"), "KELOMPOK_TIDAK_TERSEDIA"},
		{"dosen tanpa blok", newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D03"), "DOSEN_TIDAK_TERSEDIA"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := l.Schedule(context.Background(), c.b); errCode(err) != c.want {
				t.Fatalf("got %v, want %s", err, c.want)
			}
		})
	}
	for _, b := range []penjadwalan.JadwalBaru{
		newInput("CP-2026-1-01", "TERBATAS", "08:00", "D01", "D02"),
		newInput("CP-2026-1-51", "IF-102", "13:30", "D01", "D02"),
	} {
		if _, err := l.Schedule(context.Background(), b); err != nil {
			t.Fatalf("%+v: %v", b, err)
		}
	}
}

func TestScheduleConflict(t *testing.T) {
	l, d := setup(t)
	ctx := context.Background()
	if _, err := l.Schedule(ctx, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02")); err != nil {
		t.Fatal(err)
	}
	_, err := l.Schedule(ctx, newInput("CP-2026-1-03", "IF-101", "09:00", "D01", "D02"))
	if errCode(err) != "BENTROK_RUANG" {
		t.Fatalf("got %v", err)
	}
	_, err = l.Schedule(ctx, newInput("CP-2026-1-03", "IF-102", "09:00", "D01", "D02"))
	if e, _ := apperr.As(err); errCode(err) != "BENTROK_PENGUJI" || e.Detail["kode_dosen"] != "D01" {
		t.Fatalf("got %v", err)
	}
	_, err = l.Schedule(ctx, newInput("CP-2026-1-01", "IF-102", "10:00", "D01", "D02"))
	if errCode(err) != "KELOMPOK_SUDAH_TERJADWAL" {
		t.Fatalf("got %v", err)
	}
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM jadwal`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("jadwal rows = %d, err %v", n, err)
	}
}

func TestCancel(t *testing.T) {
	l, _ := setup(t)
	ctx := context.Background()
	j, err := l.Schedule(ctx, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.Cancel(ctx, j.ID)
	if err != nil || b.Status != "dibatalkan" || fmt.Sprint(b.Panel) != "[D01 D02]" || !b.Mulai.Equal(j.Mulai) ||
		b.NamaKelompok != "Kelompok 1" {
		t.Fatalf("got %+v, %v", b, err)
	}
	if _, err := l.Cancel(ctx, j.ID); errCode(err) != "JADWAL_DIBATALKAN" {
		t.Fatalf("second cancel: %v", err)
	}
	if _, err := l.Cancel(ctx, 999999); errCode(err) != "TIDAK_DITEMUKAN" {
		t.Fatalf("missing: %v", err)
	}
	if _, err := l.Schedule(ctx, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02")); err != nil {
		t.Fatalf("reschedule after cancel: %v", err)
	}
}

func mustSchedule(t *testing.T, l penjadwalan.Layanan, b penjadwalan.JadwalBaru) penjadwalan.Jadwal {
	t.Helper()
	j, err := l.Schedule(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func snapshot(t *testing.T, d *sql.DB) string {
	t.Helper()
	var s string
	err := d.QueryRow(`SELECT (SELECT coalesce(json_agg(j ORDER BY id), '[]') FROM jadwal j)::text || '|' ||
	                          (SELECT coalesce(json_agg(p ORDER BY jadwal_id, kode_dosen), '[]') FROM panel_jadwal p)::text`).Scan(&s)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func ptr[T any](v T) *T { return &v }

func TestMove(t *testing.T) {
	l, d := setup(t)
	j := mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
	p, err := l.Move(context.Background(), j.ID,
		penjadwalan.JadwalUbah{KodeRuang: ptr("IF-102"), Mulai: ptr(at("2026-12-14", "10:00"))})
	if err != nil || p.KodeRuang != "IF-102" || !p.Selesai.Equal(at("2026-12-14", "10:30")) ||
		fmt.Sprint(p.Panel) != "[D01 D02]" || !p.DibuatPada.Equal(j.DibuatPada) || p.Status != "terjadwal" ||
		p.NamaKelompok != "Kelompok 1" {
		t.Fatalf("got %+v, %v", p, err)
	}
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM panel_jadwal WHERE rentang = tstzrange($1, $2)`, p.Mulai, p.Selesai).Scan(&n); err != nil || n != 2 {
		t.Fatalf("panel rows at new range = %d, err %v", n, err)
	}
}

func TestMovePanelOnly(t *testing.T) {
	l, _ := setup(t)
	j := mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
	p, err := l.Move(context.Background(), j.ID, penjadwalan.JadwalUbah{Panel: []string{"D04", "D01"}})
	if err != nil || fmt.Sprint(p.Panel) != "[D01 D04]" || !p.Mulai.Equal(j.Mulai) || p.KodeRuang != "IF-101" {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestMoveRejected(t *testing.T) {
	l, _ := setup(t)
	ctx := context.Background()
	a := mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
	mustSchedule(t, l, newInput("CP-2026-1-02", "IF-102", "10:00", "D01", "D04"))
	c := mustSchedule(t, l, newInput("CP-2026-1-03", "IF-102", "11:00", "D01", "D02"))
	if _, err := l.Cancel(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		id   int64
		u    penjadwalan.JadwalUbah
		want string
	}{
		{"kosong", a.ID, penjadwalan.JadwalUbah{}, "VALIDASI_GAGAL"},
		{"panel kosong", a.ID, penjadwalan.JadwalUbah{Panel: []string{}}, "VALIDASI_GAGAL"},
		{"menit tidak rata", a.ID, penjadwalan.JadwalUbah{Mulai: ptr(at("2026-12-14", "09:15"))}, "VALIDASI_GAGAL"},
		{"tanpa pembimbing", a.ID, penjadwalan.JadwalUbah{Panel: []string{"D02", "D04"}}, "VALIDASI_GAGAL"},
		{"ruang bentrok", a.ID, penjadwalan.JadwalUbah{KodeRuang: ptr("IF-102"), Mulai: ptr(at("2026-12-14", "10:00"))}, "BENTROK_RUANG"},
		{"penguji bentrok", a.ID, penjadwalan.JadwalUbah{Mulai: ptr(at("2026-12-14", "10:00"))}, "BENTROK_PENGUJI"},
		{"tidak ada", 999999, penjadwalan.JadwalUbah{KodeRuang: ptr("IF-102")}, "TIDAK_DITEMUKAN"},
		{"dibatalkan", c.ID, penjadwalan.JadwalUbah{KodeRuang: ptr("IF-101")}, "JADWAL_DIBATALKAN"},
		{"ruang tidak ada", a.ID, penjadwalan.JadwalUbah{KodeRuang: ptr("X-1")}, "TIDAK_DITEMUKAN"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := l.Move(ctx, c.id, c.u); errCode(err) != c.want {
				t.Fatalf("got %v, want %s", err, c.want)
			}
		})
	}
}

func TestFailedMoveLeavesDataUnchanged(t *testing.T) {
	l, d := setup(t)
	a := mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
	mustSchedule(t, l, newInput("CP-2026-1-02", "IF-102", "10:00", "D01", "D04"))
	before := snapshot(t, d)
	_, err := l.Move(context.Background(), a.ID, penjadwalan.JadwalUbah{Mulai: ptr(at("2026-12-14", "10:00"))})
	if e, _ := apperr.As(err); errCode(err) != "BENTROK_PENGUJI" || e.Detail["kode_dosen"] != "D01" {
		t.Fatalf("got %v", err)
	}
	if after := snapshot(t, d); after != before {
		t.Fatalf("data changed:\n%s\n%s", before, after)
	}
}

func TestInjectedFailureAfterPanelDelete(t *testing.T) {
	l, d := setup(t)
	a := mustSchedule(t, l, newInput("CP-2026-1-01", "IF-101", "09:00", "D01", "D02"))
	if _, err := d.Exec(`
		CREATE FUNCTION gagal_suntik() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
		  IF NEW.kode_dosen = 'D02' THEN RAISE EXCEPTION 'gagal disuntik'; END IF;
		  RETURN NEW;
		END $$;
		CREATE TRIGGER gagal_suntik BEFORE INSERT ON panel_jadwal FOR EACH ROW EXECUTE FUNCTION gagal_suntik();`); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, d)
	_, err := l.Move(context.Background(), a.ID, penjadwalan.JadwalUbah{Mulai: ptr(at("2026-12-14", "11:00"))})
	if err == nil || !strings.Contains(err.Error(), "gagal disuntik") {
		t.Fatalf("got %v, want the injected failure", err)
	}
	if after := snapshot(t, d); after != before {
		t.Fatalf("data changed:\n%s\n%s", before, after)
	}
}
