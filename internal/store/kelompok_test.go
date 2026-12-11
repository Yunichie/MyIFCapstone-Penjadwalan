package store_test

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func seedAkun(t *testing.T, d *sql.DB) {
	t.Helper()
	_, err := d.Exec(`INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
		('D01', 'dosen', 'Dosen Satu', 'd1@contoh.test', 'h'),
		('5025231001', 'mahasiswa', 'A', 'a@contoh.test', 'h'),
		('5025231002', 'mahasiswa', 'B', 'b@contoh.test', 'h'),
		('5025231003', 'mahasiswa', 'C', 'c@contoh.test', 'h')`)
	if err != nil {
		t.Fatal(err)
	}
}

func saveKelompok(t *testing.T, d *sql.DB, k store.KelompokRecord, replace bool) string {
	t.Helper()
	tx, err := d.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	reason, err := store.SaveKelompok(context.Background(), tx, k, replace)
	if err != nil {
		t.Fatal(err)
	}
	if reason == "" {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	return reason
}

func listAll(t *testing.T, d *sql.DB) []store.KelompokRecord {
	t.Helper()
	list, _, err := store.ListKelompok(context.Background(), d, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestSaveKelompokReplacesAnggota(t *testing.T) {
	d := testdb.Open(t, "store_kelompok")
	seedAkun(t, d)
	k := store.KelompokRecord{KodeKelompok: "CP-2026-1-07", Nama: "Tujuh", Pembimbing: "D01", Anggota: []string{"5025231001", "5025231002"}}
	if r := saveKelompok(t, d, k, true); r != "" {
		t.Fatal(r)
	}

	k.Nama, k.Anggota = "Tujuh Baru", []string{"5025231002", "5025231003"}
	if r := saveKelompok(t, d, k, true); r != "" {
		t.Fatal(r)
	}
	if got := listAll(t, d); !reflect.DeepEqual(got, []store.KelompokRecord{k}) {
		t.Fatalf("list = %+v", got)
	}

	k.Nama = "Tanpa Kolom Anggota"
	if r := saveKelompok(t, d, store.KelompokRecord{KodeKelompok: k.KodeKelompok, Nama: k.Nama, Pembimbing: "D01"}, false); r != "" {
		t.Fatal(r)
	}
	if got := listAll(t, d); !reflect.DeepEqual(got, []store.KelompokRecord{k}) {
		t.Fatalf("anggota must be kept without the column: %+v", got)
	}
}

func TestSaveKelompokRejects(t *testing.T) {
	d := testdb.Open(t, "store_kelompok_tolak")
	seedAkun(t, d)
	if r := saveKelompok(t, d, store.KelompokRecord{KodeKelompok: "CP-2026-1-01", Nama: "Satu", Pembimbing: "D01", Anggota: []string{"5025231001"}}, true); r != "" {
		t.Fatal(r)
	}

	cases := []struct {
		name   string
		k      store.KelompokRecord
		reason string
	}{
		{"pembimbing mahasiswa", store.KelompokRecord{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "5025231002"}, "pembimbing harus dosen terdaftar"},
		{"pembimbing tidak ada", store.KelompokRecord{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "D99"}, "pembimbing harus dosen terdaftar"},
		{"anggota bukan mahasiswa", store.KelompokRecord{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "D01", Anggota: []string{"5025231099"}}, "5025231099 bukan mahasiswa terdaftar"},
		{"anggota kelompok lain", store.KelompokRecord{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "D01", Anggota: []string{"5025231002", "5025231001"}}, "5025231001 sudah anggota CP-2026-1-01"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if r := saveKelompok(t, d, c.k, true); r != c.reason {
				t.Fatalf("reason = %q, want %q", r, c.reason)
			}
		})
	}
	if got := listAll(t, d); len(got) != 1 {
		t.Fatalf("rejected rows must not be saved: %+v", got)
	}
}

func TestListKelompokPaging(t *testing.T) {
	d := testdb.Open(t, "store_kelompok_halaman")
	seedAkun(t, d)
	for _, kode := range []string{"CP-2026-1-03", "CP-2026-1-01", "CP-2026-1-02"} {
		if r := saveKelompok(t, d, store.KelompokRecord{KodeKelompok: kode, Nama: kode, Pembimbing: "D01"}, false); r != "" {
			t.Fatal(r)
		}
	}

	list, total, err := store.ListKelompok(context.Background(), d, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.KelompokRecord{{KodeKelompok: "CP-2026-1-03", Nama: "CP-2026-1-03", Pembimbing: "D01", Anggota: []string{}}}
	if total != 3 || !reflect.DeepEqual(list, want) {
		t.Fatalf("total=%d list=%+v", total, list)
	}
}
