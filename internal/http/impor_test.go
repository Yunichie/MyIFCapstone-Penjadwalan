package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvimport"
)

const akunHeader = "identitas,nama,email,peran\n"

func postCSV(t *testing.T, s *Server, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "text/csv")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return serve(s.Handler(), req)
}

func decodeReport(t *testing.T, w *httptest.ResponseRecorder) csvimport.Report {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var r csvimport.Report
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestImportAkunReport(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	r := decodeReport(t, postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader+
		"5025231001,Mahasiswa Satu,m1@contoh.test,mahasiswa\n"+
		"D01,Dosen Satu,d1@contoh.test,dosen\n"+
		"502523100,Mahasiswa Salah,m2@contoh.test,mahasiswa\n"))
	want := csvimport.Report{Processed: 3, Succeeded: 2, Failed: []csvimport.Failure{{Row: 4, Reason: "NRP harus 10 digit"}}}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("report = %+v", r)
	}

	var hash string
	var mustChange bool
	if err := d.QueryRow(`SELECT hash_sandi, wajib_ganti_sandi FROM akun WHERE identitas = 'D01'`).Scan(&hash, &mustChange); err != nil {
		t.Fatal(err)
	}
	if !auth.CheckPassword(hash, testConfig().InitialPassword) || !mustChange {
		t.Fatalf("imported account must use the initial password and require a change")
	}
}

func TestImportAkunAllValidHasEmptyFailures(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader+"D01,Dosen Satu,d1@contoh.test,dosen\n")
	if !strings.Contains(w.Body.String(), `"gagal":[]`) {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestImportAkunAgainUpdatesWithoutDuplicates(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	body := akunHeader + "D01,Dosen Satu,d1@contoh.test,dosen\n"
	decodeReport(t, postCSV(t, s, "/api/v1/impor/akun", tok, body))

	r := decodeReport(t, postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader+"D01,Dosen Baru,baru@contoh.test,dosen\n"))
	if r.Succeeded != 1 {
		t.Fatalf("report = %+v", r)
	}
	var n int
	var nama, email string
	d.QueryRow(`SELECT count(*) FROM akun WHERE identitas = 'D01'`).Scan(&n)
	d.QueryRow(`SELECT nama, email FROM akun WHERE identitas = 'D01'`).Scan(&nama, &email)
	if n != 1 || nama != "Dosen Baru" || email != "baru@contoh.test" {
		t.Fatalf("count=%d nama=%q email=%q", n, nama, email)
	}
}

func TestImportAkunKeepsChangedPassword(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	createAkun(t, d, "D01", "dosen", false)

	decodeReport(t, postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader+"D01,Dosen Satu,d1@contoh.test,dosen\n"))

	var hash string
	var mustChange bool
	d.QueryRow(`SELECT hash_sandi, wajib_ganti_sandi FROM akun WHERE identitas = 'D01'`).Scan(&hash, &mustChange)
	if !auth.CheckPassword(hash, testPassword) || mustChange {
		t.Fatal("re-import must not reset a changed password")
	}
}

func TestImportAkunDifferentPeran(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	createAkun(t, d, "D01", "dosen", false)

	r := decodeReport(t, postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader+
		"D01,Dosen Satu,d1@contoh.test,koordinator\n"+
		"50252310,Salah,m@contoh.test,mahasiswa\n"))
	want := []csvimport.Failure{
		{Row: 2, Reason: "peran berbeda dengan akun yang sudah ada"},
		{Row: 3, Reason: "NRP harus 10 digit"},
	}
	if r.Succeeded != 0 || !reflect.DeepEqual(r.Failed, want) {
		t.Fatalf("report = %+v", r)
	}
}

func TestImportAkunWrongHeader(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := postCSV(t, s, "/api/v1/impor/akun", tok, "nrp,nama\n")
	if w.Code != http.StatusBadRequest || errorCode(t, w) != "PERMINTAAN_RUSAK" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestImportAkunTooLarge(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	line := "D01,Dosen Satu,d1@contoh.test,dosen\n"

	w := postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader+strings.Repeat(line, maxCSVBody/len(line)+1))
	if w.Code != http.StatusBadRequest || errorMessage(t, w) != "Berkas melebihi 5 MB" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestImportAkunRoles(t *testing.T) {
	s, _ := newTestServer(t)
	ids := map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"}
	for peran, id := range ids {
		tok := tokenFor(t, s, id, peran)
		w := postCSV(t, s, "/api/v1/impor/akun", tok, akunHeader)
		if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
			t.Errorf("%s: status %d: %s", peran, w.Code, w.Body.String())
		}
	}
	if w := postCSV(t, s, "/api/v1/impor/akun", "", akunHeader); w.Code != http.StatusUnauthorized {
		t.Errorf("no token: status %d", w.Code)
	}
}
