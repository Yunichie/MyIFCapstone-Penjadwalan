package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func ruangServer(t *testing.T) (*Server, *sql.DB, string) {
	t.Helper()
	s, d := newTestServer(t)
	if _, err := d.Exec(`DELETE FROM ruang`); err != nil {
		t.Fatal(err)
	}
	return s, d, tokenFor(t, s, "KOOR1", "koordinator")
}

func decodeRuang(t *testing.T, w *httptest.ResponseRecorder, status int) ruangBody {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var b ruangBody
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	return b
}

func intPtr(n int) *int { return &n }

func TestCreateRuang(t *testing.T) {
	s, _, tok := ruangServer(t)
	h := s.Handler()

	got := decodeRuang(t, call(t, h, "POST", "/api/v1/ruang", tok, map[string]any{"kode": "R-101", "nama": " Ruang 101 ", "kapasitas": 10}), http.StatusCreated)
	if want := (ruangBody{Kode: "R-101", Nama: "Ruang 101", Kapasitas: intPtr(10), Aktif: true}); !reflect.DeepEqual(got, want) {
		t.Fatalf("created = %+v", got)
	}

	w := call(t, h, "POST", "/api/v1/ruang", tok, map[string]any{"kode": "R-101", "nama": "Lagi"})
	if w.Code != http.StatusConflict || errorCode(t, w) != "RUANG_SUDAH_ADA" {
		t.Fatalf("duplicate: status %d: %s", w.Code, w.Body.String())
	}

	w = call(t, h, "POST", "/api/v1/ruang", tok, map[string]any{"kode": "R-102", "nama": "Tanpa Kapasitas", "kapasitas": nil, "aktif": false})
	if got := decodeRuang(t, w, http.StatusCreated); got.Kapasitas != nil || got.Aktif {
		t.Fatalf("created = %+v", got)
	}
	if !strings.Contains(w.Body.String(), `"kapasitas":null`) {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestCreateRuangValidation(t *testing.T) {
	s, _, tok := ruangServer(t)
	cases := []struct {
		body  map[string]any
		field string
	}{
		{map[string]any{"kode": "R 1", "nama": "x"}, "kode"},
		{map[string]any{"kode": strings.Repeat("R", 21), "nama": "x"}, "kode"},
		{map[string]any{"kode": "R1", "nama": "  "}, "nama"},
		{map[string]any{"kode": "R1", "nama": strings.Repeat("a", 101)}, "nama"},
		{map[string]any{"kode": "R1", "nama": "x", "kapasitas": 0}, "kapasitas"},
	}
	for _, c := range cases {
		w := call(t, s.Handler(), "POST", "/api/v1/ruang", tok, c.body)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"`+c.field+`"`) {
			t.Errorf("%v: status %d: %s", c.body, w.Code, w.Body.String())
		}
	}
	if w := call(t, s.Handler(), "POST", "/api/v1/ruang", tok, `{"kode":"R1","nama":"x","lantai":2}`); w.Code != http.StatusBadRequest {
		t.Errorf("unknown field: status %d", w.Code)
	}
}

func TestListRuang(t *testing.T) {
	s, _, tok := ruangServer(t)
	h := s.Handler()
	call(t, h, "POST", "/api/v1/ruang", tok, map[string]any{"kode": "R-2", "nama": "Dua", "aktif": false})
	call(t, h, "POST", "/api/v1/ruang", tok, map[string]any{"kode": "R-1", "nama": "Satu"})

	cases := map[string][]string{"": {"R-1", "R-2"}, "?aktif=true": {"R-1"}, "?aktif=false": {"R-2"}}
	for q, want := range cases {
		w := call(t, h, "GET", "/api/v1/ruang"+q, tok, nil)
		var body struct{ Data []ruangBody }
		json.Unmarshal(w.Body.Bytes(), &body)
		got := []string{}
		for _, r := range body.Data {
			got = append(got, r.Kode)
		}
		if w.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: status %d, kode %v", q, w.Code, got)
		}
	}

	w := call(t, h, "GET", "/api/v1/ruang?aktif=ya", tok, nil)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"aktif"`) {
		t.Fatalf("aktif=ya: status %d: %s", w.Code, w.Body.String())
	}
}

func TestListRuangEmptyIsArray(t *testing.T) {
	s, _, tok := ruangServer(t)
	if w := call(t, s.Handler(), "GET", "/api/v1/ruang", tok, nil); !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestPatchRuang(t *testing.T) {
	s, _, tok := ruangServer(t)
	h := s.Handler()
	call(t, h, "POST", "/api/v1/ruang", tok, map[string]any{"kode": "R-1", "nama": "Satu", "kapasitas": 8})

	got := decodeRuang(t, call(t, h, "PATCH", "/api/v1/ruang/R-1", tok, map[string]any{"aktif": false}), http.StatusOK)
	if want := (ruangBody{Kode: "R-1", Nama: "Satu", Kapasitas: intPtr(8), Aktif: false}); !reflect.DeepEqual(got, want) {
		t.Fatalf("only aktif = %+v", got)
	}
	got = decodeRuang(t, call(t, h, "PATCH", "/api/v1/ruang/R-1", tok, `{"kapasitas":null,"nama":"Baru"}`), http.StatusOK)
	if want := (ruangBody{Kode: "R-1", Nama: "Baru", Aktif: false}); !reflect.DeepEqual(got, want) {
		t.Fatalf("clear kapasitas = %+v", got)
	}

	cases := []struct {
		body  string
		field string
	}{
		{`{}`, "body"},
		{`{"nama":null}`, "nama"},
		{`{"aktif":null}`, "aktif"},
		{`{"nama":""}`, "nama"},
		{`{"kapasitas":0}`, "kapasitas"},
	}
	for _, c := range cases {
		w := call(t, h, "PATCH", "/api/v1/ruang/R-1", tok, c.body)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"`+c.field+`"`) {
			t.Errorf("%s: status %d: %s", c.body, w.Code, w.Body.String())
		}
	}

	w := call(t, h, "PATCH", "/api/v1/ruang/R-9", tok, map[string]any{"aktif": true})
	if w.Code != http.StatusNotFound || errorCode(t, w) != "TIDAK_DITEMUKAN" {
		t.Fatalf("missing: status %d: %s", w.Code, w.Body.String())
	}
}

func TestRuangRoles(t *testing.T) {
	s, _, _ := ruangServer(t)
	ids := map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"}
	routes := []struct{ method, path, body string }{
		{"GET", "/api/v1/ruang", ""},
		{"POST", "/api/v1/ruang", `{"kode":"R-1","nama":"Satu"}`},
		{"PATCH", "/api/v1/ruang/R-1", `{"aktif":false}`},
	}
	for peran, id := range ids {
		tok := tokenFor(t, s, id, peran)
		for _, rt := range routes {
			var body any
			if rt.body != "" {
				body = rt.body
			}
			w := call(t, s.Handler(), rt.method, rt.path, tok, body)
			if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
				t.Errorf("%s %s %s: status %d", peran, rt.method, rt.path, w.Code)
			}
		}
	}
}
