package http

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestListKelompokPage(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	seedKelompokAkun(t, d)
	decodeReport(t, postCSV(t, s, "/api/v1/impor/kelompok", tok, kelompokHeader+
		"CP-2026-1-03,Tiga,D01,\n"+
		"CP-2026-1-01,Satu,D01,5025231002;5025231001\n"+
		"CP-2026-1-02,Dua,D01,5025231003\n"))

	w := call(t, s.Handler(), "GET", "/api/v1/kelompok?halaman=1&per_halaman=2", tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var got Page[kelompokBody]
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := Page[kelompokBody]{Halaman: 1, PerHalaman: 2, Total: 3, Data: []kelompokBody{
		{KodeKelompok: "CP-2026-1-01", Nama: "Satu", Pembimbing: "D01", Anggota: []string{"5025231001", "5025231002"}},
		{KodeKelompok: "CP-2026-1-02", Nama: "Dua", Pembimbing: "D01", Anggota: []string{"5025231003"}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("page = %+v", got)
	}
}

func TestListKelompokEmptyArrays(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := call(t, s.Handler(), "GET", "/api/v1/kelompok", tok, nil)
	if !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Fatalf("body = %s", w.Body.String())
	}

	seedKelompokAkun(t, d)
	decodeReport(t, postCSV(t, s, "/api/v1/impor/kelompok", tok, kelompokHeader+"CP-2026-1-01,Satu,D01,\n"))
	w = call(t, s.Handler(), "GET", "/api/v1/kelompok", tok, nil)
	if !strings.Contains(w.Body.String(), `"anggota":[]`) {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestListKelompokInvalidPage(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	for _, q := range []string{"per_halaman=101", "halaman=0", "halaman=abc"} {
		w := call(t, s.Handler(), "GET", "/api/v1/kelompok?"+q, tok, nil)
		if w.Code != http.StatusUnprocessableEntity || errorCode(t, w) != "VALIDASI_GAGAL" {
			t.Errorf("%s: status %d: %s", q, w.Code, w.Body.String())
		}
	}
}

func TestListKelompokRoles(t *testing.T) {
	s, _ := newTestServer(t)
	ids := map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"}
	for peran, id := range ids {
		w := call(t, s.Handler(), "GET", "/api/v1/kelompok", tokenFor(t, s, id, peran), nil)
		if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
			t.Errorf("%s: status %d: %s", peran, w.Code, w.Body.String())
		}
	}
}
