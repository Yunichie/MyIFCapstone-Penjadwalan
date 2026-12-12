package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
)

// CP-2026-1-01: proposal terjadwal
// CP-2026-1-02: proposal dibatalkan only
// CP-2026-1-03: akhir terjadwal only
// CP-2026-1-04: none
func seedUnscheduled(t *testing.T, s *Server, d *sql.DB, tok string) {
	t.Helper()
	seedGroupAccounts(t, d)
	decodeReport(t, postCSV(t, s, "/api/v1/impor/kelompok", tok, kelompokHeader+
		"CP-2026-1-04,Empat,D01,\n"+
		"CP-2026-1-01,Satu,D01,5025231002;5025231001\n"+
		"CP-2026-1-02,Dua,D01,5025231003\n"+
		"CP-2026-1-03,Tiga,D01,\n"))
	insertJadwal(t, d, "CP-2026-1-01", "proposal", "IF-101", "2026-12-14 09:00+07", "2026-12-14 09:30+07", "terjadwal")
	insertJadwal(t, d, "CP-2026-1-02", "proposal", "IF-101", "2026-12-14 09:00+07", "2026-12-14 09:30+07", "dibatalkan")
	insertJadwal(t, d, "CP-2026-1-03", "akhir", "IF-102", "2027-01-11 09:00+07", "2027-01-11 10:00+07", "terjadwal")
}

func insertJadwal(t *testing.T, d *sql.DB, kode, jenis, ruang, mulai, selesai, status string) {
	t.Helper()
	_, err := d.Exec(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang, status)
		VALUES ($1, $2, $3, tstzrange($4::timestamptz, $5::timestamptz, '[)'), $6)`,
		kode, jenis, ruang, mulai, selesai, status)
	if err != nil {
		t.Fatal(err)
	}
}

func getUnscheduled(t *testing.T, s *Server, tok, query string) Page[kelompokBody] {
	t.Helper()
	w := call(t, s.Handler(), "GET", "/api/v1/kelompok/belum-terjadwal?"+query, tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %s", query, w.Code, w.Body.String())
	}
	var got Page[kelompokBody]
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func kodes(p Page[kelompokBody]) []string {
	out := []string{}
	for _, k := range p.Data {
		out = append(out, k.KodeKelompok)
	}
	return out
}

func TestUnscheduledGroupsFilterPerJenis(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	seedUnscheduled(t, s, d, tok)

	cases := map[string][]string{
		"proposal": {"CP-2026-1-02", "CP-2026-1-03", "CP-2026-1-04"},
		"akhir":    {"CP-2026-1-01", "CP-2026-1-02", "CP-2026-1-04"},
	}
	for jenis, want := range cases {
		got := getUnscheduled(t, s, tok, "jenis="+jenis)
		if !reflect.DeepEqual(kodes(got), want) || got.Total != len(want) || got.Halaman != 1 || got.PerHalaman != 20 {
			t.Errorf("%s: got %+v, want kode %v", jenis, got, want)
		}
	}
}

func TestUnscheduledGroupsBody(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	seedUnscheduled(t, s, d, tok)

	got := getUnscheduled(t, s, tok, "jenis=akhir&per_halaman=1")
	want := Page[kelompokBody]{Halaman: 1, PerHalaman: 1, Total: 3, Data: []kelompokBody{
		{KodeKelompok: "CP-2026-1-01", Nama: "Satu", Pembimbing: "D01", Anggota: []string{"5025231001", "5025231002"}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("page = %+v", got)
	}

	w := call(t, s.Handler(), "GET", "/api/v1/kelompok/belum-terjadwal?jenis=proposal&halaman=3&per_halaman=1", tok, nil)
	if !strings.Contains(w.Body.String(), `"anggota":[]`) {
		t.Fatalf("anggota kosong harus [] bukan null: %s", w.Body.String())
	}
}

func TestUnscheduledGroupsPaging(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	seedUnscheduled(t, s, d, tok)

	got := getUnscheduled(t, s, tok, "jenis=proposal&halaman=2&per_halaman=2")
	if !reflect.DeepEqual(kodes(got), []string{"CP-2026-1-04"}) || got.Total != 3 || got.Halaman != 2 || got.PerHalaman != 2 {
		t.Fatalf("halaman 2 = %+v", got)
	}

	w := call(t, s.Handler(), "GET", "/api/v1/kelompok/belum-terjadwal?jenis=proposal&halaman=9", tok, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"data":[]`) || !strings.Contains(w.Body.String(), `"total":3`) {
		t.Fatalf("halaman lewat batas: status %d: %s", w.Code, w.Body.String())
	}
}

func TestUnscheduledGroupsAfterCancel(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	seedUnscheduled(t, s, d, tok)

	var id int64
	if err := d.QueryRow(`SELECT id FROM jadwal WHERE kode_kelompok = 'CP-2026-1-01' AND status = 'terjadwal'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	got := getUnscheduled(t, s, tok, "jenis=proposal")
	want := []string{"CP-2026-1-01", "CP-2026-1-02", "CP-2026-1-03", "CP-2026-1-04"}
	if !reflect.DeepEqual(kodes(got), want) || got.Total != 4 {
		t.Fatalf("setelah batal = %+v", got)
	}
}

func TestUnscheduledGroupsEmpty(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	w := call(t, s.Handler(), "GET", "/api/v1/kelompok/belum-terjadwal?jenis=proposal", tok, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"data":[]`) || !strings.Contains(w.Body.String(), `"total":0`) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestUnscheduledGroupsValidation(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	cases := map[string][]string{
		"":                                  {"jenis"},
		"jenis=":                            {"jenis"},
		"jenis=sidang":                      {"jenis"},
		"jenis=PROPOSAL":                    {"jenis"},
		"jenis=proposal&halaman=0":          {"halaman"},
		"jenis=proposal&halaman=abc":        {"halaman"},
		"jenis=proposal&per_halaman=0":      {"per_halaman"},
		"jenis=proposal&per_halaman=101":    {"per_halaman"},
		"jenis=x&halaman=0&per_halaman=101": {"jenis", "halaman", "per_halaman"},
	}
	for q, fields := range cases {
		w := call(t, s.Handler(), "GET", "/api/v1/kelompok/belum-terjadwal?"+q, tok, nil)
		if w.Code != http.StatusUnprocessableEntity || errorCode(t, w) != "VALIDASI_GAGAL" {
			t.Errorf("%q: status %d: %s", q, w.Code, w.Body.String())
			continue
		}
		var b struct {
			Error struct {
				Detail map[string]any `json:"detail"`
			} `json:"error"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &b)
		if len(b.Error.Detail) != len(fields) {
			t.Errorf("%q: detail = %v, want keys %v", q, b.Error.Detail, fields)
		}
		for _, f := range fields {
			if _, ok := b.Error.Detail[f]; !ok {
				t.Errorf("%q: detail tidak memuat %s: %v", q, f, b.Error.Detail)
			}
		}
	}
}

func TestUnscheduledGroupsAuth(t *testing.T) {
	s, d := newTestServer(t)
	const path = "/api/v1/kelompok/belum-terjadwal?jenis=proposal"

	if w := call(t, s.Handler(), "GET", path, "", nil); w.Code != http.StatusUnauthorized || errorCode(t, w) != "TIDAK_TERAUTENTIKASI" {
		t.Errorf("tanpa token: status %d: %s", w.Code, w.Body.String())
	}
	if w := call(t, s.Handler(), "GET", path, "bukan-token", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("token rusak: status %d: %s", w.Code, w.Body.String())
	}

	for peran, id := range map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"} {
		w := call(t, s.Handler(), "GET", path, tokenFor(t, s, id, peran), nil)
		if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
			t.Errorf("%s: status %d: %s", peran, w.Code, w.Body.String())
		}
	}

	createAccount(t, d, "KOOR2", "koordinator", true)
	tok, _, err := s.auth.Issuer.Issue(auth.User{Identitas: "KOOR2", Peran: "koordinator"})
	if err != nil {
		t.Fatal(err)
	}
	if w := call(t, s.Handler(), "GET", path, tok, nil); w.Code != http.StatusForbidden || errorCode(t, w) != "GANTI_SANDI_WAJIB" {
		t.Errorf("wajib ganti sandi: status %d: %s", w.Code, w.Body.String())
	}
}

func TestUnscheduledGroupsRouteNotShadowed(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	seedUnscheduled(t, s, d, tok)
	w := call(t, s.Handler(), "GET", "/api/v1/kelompok/CP-2026-1-04/ketersediaan?jenis=proposal", tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	w = call(t, s.Handler(), "GET", "/api/v1/kelompok", tok, nil)
	if !strings.Contains(w.Body.String(), `"total":4`) {
		t.Fatalf("GET /kelompok: %s", w.Body.String())
	}
}
