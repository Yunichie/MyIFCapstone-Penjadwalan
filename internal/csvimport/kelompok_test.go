package csvimport_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvimport"
)

const (
	kelompokHeader        = "kode_kelompok,nama,pembimbing\n"
	kelompokAnggotaHeader = "kode_kelompok,nama,pembimbing,anggota\n"
)

func parseKelompok(t *testing.T, body string) ([]csvimport.KelompokRow, []csvimport.Failure, int) {
	t.Helper()
	rows, failures, total, err := csvimport.ParseKelompok(strings.NewReader(body))
	if err != nil {
		t.Fatalf("ParseKelompok: %v", err)
	}
	return rows, failures, total
}

func TestParseKelompokWithoutAnggota(t *testing.T) {
	rows, failures, total := parseKelompok(t, kelompokHeader+"CP-2026-1-07, Kelompok Tujuh ,D01\n")
	want := []csvimport.KelompokRow{{Row: 2, KodeKelompok: "CP-2026-1-07", Nama: "Kelompok Tujuh", Pembimbing: "D01"}}
	if !reflect.DeepEqual(rows, want) || len(failures) != 0 || total != 1 {
		t.Fatalf("rows=%+v failures=%+v total=%d", rows, failures, total)
	}
}

func TestParseKelompokWithAnggota(t *testing.T) {
	rows, failures, _ := parseKelompok(t, kelompokAnggotaHeader+
		"CP-2026-1-07,Kelompok Tujuh,D01,5025231002; 5025231001;5025231002\n"+
		"CP-2026-1-08,Kelompok Delapan,D02,\n")
	want := []csvimport.KelompokRow{
		{Row: 2, KodeKelompok: "CP-2026-1-07", Nama: "Kelompok Tujuh", Pembimbing: "D01", Anggota: []string{"5025231001", "5025231002"}, ReplaceAnggota: true},
		{Row: 3, KodeKelompok: "CP-2026-1-08", Nama: "Kelompok Delapan", Pembimbing: "D02", Anggota: []string{}, ReplaceAnggota: true},
	}
	if !reflect.DeepEqual(rows, want) || len(failures) != 0 {
		t.Fatalf("rows=%+v failures=%+v", rows, failures)
	}
}

func TestParseKelompokWrongHeader(t *testing.T) {
	_, _, _, err := csvimport.ParseKelompok(strings.NewReader("kode,nama,pembimbing\n"))
	if e, ok := apperr.As(err); !ok || e.Code != "PERMINTAAN_RUSAK" {
		t.Fatalf("err = %v, want PERMINTAAN_RUSAK", err)
	}
}

func TestParseKelompokRowFailures(t *testing.T) {
	cases := []struct {
		name, line, reason string
	}{
		{"kode", "CP-26-1-07,Kelompok,D01,", "kode kelompok harus berformat CP-YYYY-n-nn"},
		{"nama kosong", "CP-2026-1-07,,D01,", "nama wajib diisi"},
		{"nama panjang", "CP-2026-1-07," + strings.Repeat("a", 201) + ",D01,", "nama maksimal 200 karakter"},
		{"pembimbing", "CP-2026-1-07,Kelompok,D-1,", "kode pembimbing harus 2–10 huruf atau angka"},
		{"nrp anggota", "CP-2026-1-07,Kelompok,D01,5025231001;123", "anggota 123 bukan NRP 10 digit"},
		{"kolom kurang", "CP-2026-1-07,Kelompok,D01", "jumlah kolom harus 4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, failures, total := parseKelompok(t, kelompokAnggotaHeader+c.line+"\n")
			want := []csvimport.Failure{{Row: 2, Reason: c.reason}}
			if len(rows) != 0 || !reflect.DeepEqual(failures, want) || total != 1 {
				t.Fatalf("rows=%+v failures=%+v total=%d", rows, failures, total)
			}
		})
	}
}

func TestParseKelompokDuplicateKode(t *testing.T) {
	rows, failures, _ := parseKelompok(t, kelompokHeader+
		"CP-2026-1-07,Kelompok Tujuh,D01\n"+
		"CP-2026-1-07,Kelompok Kembar,D02\n")
	want := []csvimport.Failure{{Row: 3, Reason: "kode kelompok ganda dalam berkas"}}
	if len(rows) != 1 || !reflect.DeepEqual(failures, want) {
		t.Fatalf("rows=%+v failures=%+v", rows, failures)
	}
}
