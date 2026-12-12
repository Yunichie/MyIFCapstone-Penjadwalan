package store_test

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func seedBelumTerjadwal(t *testing.T, d *sql.DB) {
	t.Helper()
	seedAccount(t, d)
	groups := []store.KelompokRecord{
		{KodeKelompok: "CP-2026-1-04", Nama: "Empat", Pembimbing: "D01"},
		{KodeKelompok: "CP-2026-1-01", Nama: "Satu", Pembimbing: "D01", Anggota: []string{"5025231002", "5025231001"}},
		{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "D01", Anggota: []string{"5025231003"}},
		{KodeKelompok: "CP-2026-1-03", Nama: "Tiga", Pembimbing: "D01"},
	}
	for _, k := range groups {
		if r := saveGroup(t, d, k, true); r != "" {
			t.Fatal(r)
		}
	}
	addSchedule(t, d, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 09:00+07,2026-12-14 09:30+07)", "D01")
	batal := addSchedule(t, d, "CP-2026-1-02", "proposal", "IF-102", "[2026-12-14 09:00+07,2026-12-14 09:30+07)")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, batal); err != nil {
		t.Fatal(err)
	}
	addSchedule(t, d, "CP-2026-1-03", "akhir", "IF-101", "[2027-01-11 09:00+07,2027-01-11 10:00+07)")
}

func unscheduledKodes(t *testing.T, d *sql.DB, jenis string, page, perPage int) ([]string, int) {
	t.Helper()
	list, total, err := store.ListUnscheduledGroups(context.Background(), d, jenis, page, perPage)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, k := range list {
		out = append(out, k.KodeKelompok)
	}
	return out, total
}

func TestListUnscheduledGroupsPerJenis(t *testing.T) {
	d := testdb.Open(t, "store_belum_terjadwal")
	seedBelumTerjadwal(t, d)

	cases := []struct {
		jenis string
		want  []string
	}{
		{"proposal", []string{"CP-2026-1-02", "CP-2026-1-03", "CP-2026-1-04"}},
		{"akhir", []string{"CP-2026-1-01", "CP-2026-1-02", "CP-2026-1-04"}},
	}
	for _, c := range cases {
		got, total := unscheduledKodes(t, d, c.jenis, 1, 20)
		if !reflect.DeepEqual(got, c.want) || total != len(c.want) {
			t.Errorf("%s: total=%d kode=%v, want %v", c.jenis, total, got, c.want)
		}
	}
}

func TestListUnscheduledGroupsRowContent(t *testing.T) {
	d := testdb.Open(t, "store_belum_terjadwal_isi")
	seedBelumTerjadwal(t, d)

	list, _, err := store.ListUnscheduledGroups(context.Background(), d, "akhir", 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.KelompokRecord{
		{KodeKelompok: "CP-2026-1-01", Nama: "Satu", Pembimbing: "D01", Anggota: []string{"5025231001", "5025231002"}},
		{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "D01", Anggota: []string{"5025231003"}},
		{KodeKelompok: "CP-2026-1-04", Nama: "Empat", Pembimbing: "D01", Anggota: []string{}},
	}
	if !reflect.DeepEqual(list, want) {
		t.Fatalf("list = %+v", list)
	}
}

func TestListUnscheduledGroupsPaging(t *testing.T) {
	d := testdb.Open(t, "store_belum_terjadwal_halaman")
	seedBelumTerjadwal(t, d)

	got, total := unscheduledKodes(t, d, "proposal", 2, 2)
	if !reflect.DeepEqual(got, []string{"CP-2026-1-04"}) || total != 3 {
		t.Fatalf("halaman 2: total=%d kode=%v", total, got)
	}
	got, total = unscheduledKodes(t, d, "proposal", 9, 2)
	if len(got) != 0 || total != 3 {
		t.Fatalf("halaman lewat batas: total=%d kode=%v", total, got)
	}
}

func TestListUnscheduledGroupsAfterCancel(t *testing.T) {
	d := testdb.Open(t, "store_belum_terjadwal_batal")
	seedBelumTerjadwal(t, d)

	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE kode_kelompok = 'CP-2026-1-01' AND jenis = 'proposal'`); err != nil {
		t.Fatal(err)
	}
	got, total := unscheduledKodes(t, d, "proposal", 1, 20)
	want := []string{"CP-2026-1-01", "CP-2026-1-02", "CP-2026-1-03", "CP-2026-1-04"}
	if !reflect.DeepEqual(got, want) || total != 4 {
		t.Fatalf("total=%d kode=%v", total, got)
	}
}

func TestListUnscheduledGroupsEmpty(t *testing.T) {
	d := testdb.Open(t, "store_belum_terjadwal_kosong")
	list, total, err := store.ListUnscheduledGroups(context.Background(), d, "proposal", 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || list == nil || len(list) != 0 {
		t.Fatalf("total=%d list=%#v", total, list)
	}
}
