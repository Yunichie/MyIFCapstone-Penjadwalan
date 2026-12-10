package csvimport_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvimport"
)

const header = "identitas,nama,email,peran\n"

func parse(t *testing.T, body string) ([]csvimport.AkunRow, []csvimport.Failure, int) {
	t.Helper()
	rows, failures, total, err := csvimport.ParseAkun(strings.NewReader(body))
	if err != nil {
		t.Fatalf("ParseAkun: %v", err)
	}
	return rows, failures, total
}

func TestParseAkunValid(t *testing.T) {
	rows, failures, total := parse(t, header+
		"5025231001,Mahasiswa Satu,m1@contoh.test,mahasiswa\n"+
		" D01 , Dosen Satu , d1@contoh.test , dosen \n"+
		"MTR-001,Mitra Satu,mtr1@contoh.test,mitra\n"+
		"KOOR2,Koordinator Dua,k2@contoh.test,koordinator\n")
	want := []csvimport.AkunRow{
		{Row: 2, Identitas: "5025231001", Nama: "Mahasiswa Satu", Email: "m1@contoh.test", Peran: "mahasiswa"},
		{Row: 3, Identitas: "D01", Nama: "Dosen Satu", Email: "d1@contoh.test", Peran: "dosen"},
		{Row: 4, Identitas: "MTR-001", Nama: "Mitra Satu", Email: "mtr1@contoh.test", Peran: "mitra"},
		{Row: 5, Identitas: "KOOR2", Nama: "Koordinator Dua", Email: "k2@contoh.test", Peran: "koordinator"},
	}
	if !reflect.DeepEqual(rows, want) || len(failures) != 0 || total != 4 {
		t.Fatalf("got rows=%+v failures=%+v total=%d", rows, failures, total)
	}
}

func TestParseAkunWrongHeader(t *testing.T) {
	for _, body := range []string{"", "nrp,nama,email,peran\n", "identitas,nama,email\n"} {
		_, _, _, err := csvimport.ParseAkun(strings.NewReader(body))
		if e, ok := apperr.As(err); !ok || e.Code != "PERMINTAAN_RUSAK" {
			t.Errorf("body %q: err = %v, want PERMINTAAN_RUSAK", body, err)
		}
	}
}

func TestParseAkunBOM(t *testing.T) {
	rows, failures, _ := parse(t, "\xef\xbb\xbf"+header+"D01,Dosen Satu,d1@contoh.test,dosen\n")
	if len(rows) != 1 || len(failures) != 0 {
		t.Fatalf("rows=%+v failures=%+v", rows, failures)
	}
}

func TestParseAkunRowFailures(t *testing.T) {
	cases := []struct {
		name, line, reason string
	}{
		{"nrp 9 digit", "502523100,Mahasiswa,m@contoh.test,mahasiswa", "NRP harus 10 digit"},
		{"kode dosen", "D-01,Dosen,d@contoh.test,dosen", "kode dosen harus 2–10 huruf atau angka"},
		{"kode mitra", "MTR-12,Mitra,m@contoh.test,mitra", "kode mitra harus berformat MTR-nnn"},
		{"identitas koordinator kosong", ",Koordinator,k@contoh.test,koordinator", "identitas wajib diisi"},
		{"peran", "D01,Dosen,d@contoh.test,admin", "peran harus mahasiswa, dosen, mitra, atau koordinator"},
		{"nama kosong", "D01,,d@contoh.test,dosen", "nama wajib diisi"},
		{"nama panjang", "D01," + strings.Repeat("a", 201) + ",d@contoh.test,dosen", "nama maksimal 200 karakter"},
		{"email", "D01,Dosen,bukan-email,dosen", "email tidak valid"},
		{"email dengan nama", "D01,Dosen,Dosen <d@contoh.test>,dosen", "email tidak valid"},
		{"kolom kurang", "D01,Dosen,d@contoh.test", "jumlah kolom harus 4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, failures, total := parse(t, header+c.line+"\n")
			want := []csvimport.Failure{{Row: 2, Reason: c.reason}}
			if len(rows) != 0 || !reflect.DeepEqual(failures, want) || total != 1 {
				t.Fatalf("rows=%+v failures=%+v total=%d", rows, failures, total)
			}
		})
	}
}

func TestParseAkunDuplicateIdentitas(t *testing.T) {
	rows, failures, total := parse(t, header+
		"D01,Dosen Satu,d1@contoh.test,dosen\n"+
		"D01,Dosen Kembar,d2@contoh.test,dosen\n")
	if len(rows) != 1 || rows[0].Row != 2 || total != 2 {
		t.Fatalf("rows=%+v total=%d", rows, total)
	}
	want := []csvimport.Failure{{Row: 3, Reason: "identitas ganda dalam berkas"}}
	if !reflect.DeepEqual(failures, want) {
		t.Fatalf("failures=%+v", failures)
	}
}

func TestParseAkunRowNumbersFollowFileLines(t *testing.T) {
	rows, failures, total := parse(t, header+
		"D01,Dosen Satu,d1@contoh.test,dosen\n"+
		"\n"+
		"D02,Dosen Dua,bukan-email,dosen\n"+
		"\"D03,Dosen Tiga,d3@contoh.test,dosen\n")
	if len(rows) != 1 || total != 3 {
		t.Fatalf("rows=%+v total=%d", rows, total)
	}
	want := []csvimport.Failure{{Row: 4, Reason: "email tidak valid"}, {Row: 5, Reason: "format CSV tidak valid"}}
	if !reflect.DeepEqual(failures, want) {
		t.Fatalf("failures=%+v", failures)
	}
}

func TestNewReportFailuresNeverNil(t *testing.T) {
	r := csvimport.NewReport(2, nil)
	if r.Failed == nil || r.Processed != 2 || r.Succeeded != 0 {
		t.Fatalf("report = %+v", r)
	}
}
