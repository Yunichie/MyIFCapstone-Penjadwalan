package store_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

const fixtureJadwalSaya = `
INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
  ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'x'),
  ('D02', 'dosen', 'Dosen Dua', 'd02@contoh.test', 'x'),
  ('D03', 'dosen', 'Dosen Tiga', 'd03@contoh.test', 'x'),
  ('D99', 'dosen', 'Dosen Kosong', 'd99@contoh.test', 'x'),
  ('5025000001', 'mahasiswa', 'Mahasiswa Satu', 'm1@contoh.test', 'x'),
  ('5025000002', 'mahasiswa', 'Mahasiswa Dua', 'm2@contoh.test', 'x'),
  ('5025000003', 'mahasiswa', 'Mahasiswa Tiga', 'm3@contoh.test', 'x');
INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES
  ('CP-2026-1-01', 'Kelompok Satu', 'D01'),
  ('CP-2026-1-02', 'Kelompok Dua', 'D02');
INSERT INTO anggota_kelompok (kode_kelompok, nrp) VALUES
  ('CP-2026-1-01', '5025000001'),
  ('CP-2026-1-02', '5025000002');`

func addSchedule(t *testing.T, d *sql.DB, kelompok, jenis, ruang, rentang string, panel ...string) int64 {
	t.Helper()
	var id int64
	err := d.QueryRow(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang) VALUES ($1, $2, $3, $4::tstzrange) RETURNING id`,
		kelompok, jenis, ruang, rentang).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	for _, dosen := range panel {
		_, err := d.Exec(`INSERT INTO panel_jadwal (jadwal_id, kode_dosen, rentang, status) SELECT id, $2, rentang, status FROM jadwal WHERE id = $1`, id, dosen)
		if err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func ids(baris []store.BarisJadwal) string {
	out := make([]int64, len(baris))
	for i, b := range baris {
		out[i] = b.ID
	}
	return fmt.Sprint(out)
}

func TestMySchedules(t *testing.T) {
	d := testdb.Open(t, "jadwal_saya")
	ctx := context.Background()
	if _, err := d.Exec(fixtureJadwalSaya); err != nil {
		t.Fatal(err)
	}

	j1 := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 10:00+07, 2026-12-14 10:30+07)", "D01", "D02")
	j2 := addSchedule(t, d, "CP-2026-1-01", "akhir", "IF-101", "[2027-01-11 09:00+07, 2027-01-11 10:00+07)", "D01", "D03")
	j3 := addSchedule(t, d, "CP-2026-1-02", "proposal", "IF-102", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)", "D02", "D03")
	j4 := addSchedule(t, d, "CP-2026-1-02", "akhir", "IF-102", "[2027-01-11 09:00+07, 2027-01-11 10:00+07)", "D02")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, j4); err != nil {
		t.Fatal(err)
	}

	dosen := []struct {
		nama, kode, jenis string
		want              []int64
	}{
		{"D01 semua jenis", "D01", "", []int64{j1, j2}},
		{"D02 urut menurut mulai, batal tidak muncul", "D02", "", []int64{j3, j1}},
		{"D03", "D03", "", []int64{j3, j2}},
		{"D01 hanya akhir", "D01", "akhir", []int64{j2}},
		{"D01 hanya proposal", "D01", "proposal", []int64{j1}},
		{"D02 akhir hanya yang dibatalkan", "D02", "akhir", []int64{}},
		{"dosen tanpa jadwal", "D99", "", []int64{}},
	}
	for _, c := range dosen {
		t.Run(c.nama, func(t *testing.T) {
			got, err := store.LecturerSchedules(ctx, d, c.kode, c.jenis)
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || ids(got) != fmt.Sprint(c.want) {
				t.Fatalf("got %v (nil=%v), want %v", ids(got), got == nil, c.want)
			}
		})
	}

	mhs := []struct {
		nama, nrp, jenis string
		want             []int64
	}{
		{"mahasiswa kelompok 1", "5025000001", "", []int64{j1, j2}},
		{"mahasiswa kelompok 2, batal tidak muncul", "5025000002", "", []int64{j3}},
		{"mahasiswa filter akhir", "5025000001", "akhir", []int64{j2}},
		{"mahasiswa tanpa kelompok", "5025000003", "", []int64{}},
	}
	for _, c := range mhs {
		t.Run(c.nama, func(t *testing.T) {
			got, err := store.StudentSchedules(ctx, d, c.nrp, c.jenis)
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || ids(got) != fmt.Sprint(c.want) {
				t.Fatalf("got %v (nil=%v), want %v", ids(got), got == nil, c.want)
			}
		})
	}
}

func TestMySchedulesRowContent(t *testing.T) {
	d := testdb.Open(t, "jadwal_saya_isi")
	if _, err := d.Exec(fixtureJadwalSaya); err != nil {
		t.Fatal(err)
	}
	id := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 10:00+07, 2026-12-14 10:30+07)", "D02", "D01")

	got, err := store.LecturerSchedules(context.Background(), d, "D01", "")
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	b := got[0]
	wib := time.FixedZone("WIB", 7*3600)
	if b.ID != id || b.KodeKelompok != "CP-2026-1-01" || b.NamaKelompok != "Kelompok Satu" ||
		b.Jenis != "proposal" || b.KodeRuang != "IF-101" || b.Status != "terjadwal" ||
		!b.Mulai.Equal(time.Date(2026, 12, 14, 10, 0, 0, 0, wib)) ||
		!b.Selesai.Equal(time.Date(2026, 12, 14, 10, 30, 0, 0, wib)) ||
		fmt.Sprint(b.Panel) != "[D01 D02]" {
		t.Fatalf("got %+v", b)
	}
}

func TestExportSchedules(t *testing.T) {
	d := testdb.Open(t, "jadwal_ekspor")
	if _, err := d.Exec(fixtureJadwalSaya); err != nil {
		t.Fatal(err)
	}
	j1 := addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 10:00+07, 2026-12-14 10:30+07)", "D03", "D01")
	j2 := addSchedule(t, d, "CP-2026-1-02", "proposal", "IF-102", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)", "D02")
	addSchedule(t, d, "CP-2026-1-01", "akhir", "IF-101", "[2027-01-11 09:00+07, 2027-01-11 10:00+07)", "D01")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, j2); err != nil {
		t.Fatal(err)
	}

	got, err := store.ExportSchedules(context.Background(), d, "proposal")
	if err != nil {
		t.Fatal(err)
	}
	if ids(got) != fmt.Sprint([]int64{j2, j1}) {
		t.Fatalf("ids = %s, want [%d %d]", ids(got), j2, j1)
	}
	if got[0].Status != "dibatalkan" || strings.Join(got[1].Panel, ";") != "D01;D03" || got[1].NamaKelompok != "Kelompok Satu" {
		t.Fatalf("rows = %+v", got)
	}
}
