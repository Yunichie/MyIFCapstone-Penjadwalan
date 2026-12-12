package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

type blokJSON struct {
	Mulai   string `json:"mulai"`
	Selesai string `json:"selesai"`
}

func blok14(from, to string) blokJSON {
	return blokJSON{Mulai: "2026-12-14T" + from + ":00+07:00", Selesai: "2026-12-14T" + to + ":00+07:00"}
}

func putBlocks(t *testing.T, s *Server, tok string, blocks ...blokJSON) *httptest.ResponseRecorder {
	t.Helper()
	if blocks == nil {
		blocks = []blokJSON{}
	}
	return call(t, s.Handler(), "PUT", "/api/v1/ketersediaan/saya/proposal", tok, map[string]any{"blok": blocks})
}

func getBlocks(t *testing.T, s *Server, tok string) []blokJSON {
	t.Helper()
	w := call(t, s.Handler(), "GET", "/api/v1/ketersediaan/saya?jenis=proposal", tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET status %d: %s", w.Code, w.Body.String())
	}
	var b struct {
		KodeDosen string     `json:"kode_dosen"`
		Jenis     string     `json:"jenis"`
		Blok      []blokJSON `json:"blok"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil || b.KodeDosen != "D01" || b.Jenis != "proposal" || b.Blok == nil {
		t.Fatalf("body %s: %v", w.Body.String(), err)
	}
	return b.Blok
}

func expectBlocks(t *testing.T, got []blokJSON, want ...blokJSON) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("blok = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("blok = %v, want %v", got, want)
		}
	}
}

func scheduleWithPanel(t *testing.T, d *sql.DB, from, to, status string, panel ...string) int64 {
	t.Helper()
	if _, err := d.Exec(`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', $1) ON CONFLICT DO NOTHING`, panel[0]); err != nil {
		t.Fatal(err)
	}
	var id int64
	err := d.QueryRow(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang, status)
		VALUES ('CP-2026-1-01', 'proposal', 'IF-101', tstzrange($1::timestamptz, $2::timestamptz, '[)'), $3) RETURNING id`,
		"2026-12-14 "+from+"+07", "2026-12-14 "+to+"+07", status).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range panel {
		_, err := d.Exec(`INSERT INTO panel_jadwal (jadwal_id, kode_dosen, rentang, status) SELECT id, $2, rentang, status FROM jadwal WHERE id = $1`, id, p)
		if err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func TestMyAvailabilityRoundTrip(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")

	w := putBlocks(t, s, tok, blok14("13:00", "14:00"), blok14("08:00", "09:00"), blok14("09:00", "10:00"))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"mulai":"2026-12-14T08:00:00+07:00","selesai":"2026-12-14T10:00:00+07:00"`) {
		t.Fatalf("PUT status %d: %s", w.Code, w.Body.String())
	}
	expectBlocks(t, getBlocks(t, s, tok), blok14("08:00", "10:00"), blok14("13:00", "14:00"))

	if w := putBlocks(t, s, tok); w.Code != http.StatusOK {
		t.Fatalf("clear status %d: %s", w.Code, w.Body.String())
	}
	expectBlocks(t, getBlocks(t, s, tok))
}

func TestMyAvailabilityRequiresBlok(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")
	putBlocks(t, s, tok, blok14("08:00", "09:00"))

	for _, body := range []string{`{"blok":null}`, `{}`} {
		w := call(t, s.Handler(), "PUT", "/api/v1/ketersediaan/saya/proposal", tok, body)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"blok":"wajib diisi"`) {
			t.Errorf("%s: status %d: %s", body, w.Code, w.Body.String())
		}
	}
	expectBlocks(t, getBlocks(t, s, tok), blok14("08:00", "09:00"))
}

func TestMyAvailabilityValidation(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")

	w := putBlocks(t, s, tok, blok14("08:00", "09:00"), blokJSON{"2026-12-21T08:00:00+07:00", "2026-12-21T09:00:00+07:00"}, blok14("09:15", "10:00"))
	if w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), `"blok[1]":"di luar jendela tanggal jenis sidang"`) ||
		!strings.Contains(w.Body.String(), `"blok[2].mulai"`) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}

	w = call(t, s.Handler(), "PUT", "/api/v1/ketersediaan/saya/proposal", tok, `{"blok":[{"mulai":"2026-12-14T08:00:00","selesai":"2026-12-14T09:00:00"}]}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("time without offset: status %d", w.Code)
	}
}

func TestMyAvailabilityInUse(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")
	putBlocks(t, s, tok, blok14("08:00", "12:00"))
	id := scheduleWithPanel(t, d, "09:00", "09:30", "terjadwal", "D01")

	w := putBlocks(t, s, tok, blok14("10:00", "12:00"))
	if w.Code != http.StatusConflict || errorCode(t, w) != "KETERSEDIAAN_DIPAKAI" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var b struct {
		Error struct {
			Detail struct {
				JadwalID int64 `json:"jadwal_id"`
			} `json:"detail"`
		} `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &b)
	if b.Error.Detail.JadwalID != id {
		t.Fatalf("jadwal_id = %d, want %d", b.Error.Detail.JadwalID, id)
	}
	expectBlocks(t, getBlocks(t, s, tok), blok14("08:00", "12:00"))
}

func TestMyAvailabilityCancelledScheduleAllowsRemoval(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")
	putBlocks(t, s, tok, blok14("08:00", "12:00"))
	scheduleWithPanel(t, d, "09:00", "09:30", "dibatalkan", "D01")

	if w := putBlocks(t, s, tok, blok14("10:00", "12:00")); w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestAvailabilityJenisParam(t *testing.T) {
	s, _ := newTestServer(t)
	dosen := tokenFor(t, s, "D01", "dosen")
	koor := tokenFor(t, s, "KOOR1", "koordinator")
	h := s.Handler()

	for _, c := range []struct{ tok, path, field string }{
		{dosen, "/api/v1/ketersediaan/saya", "jenis"},
		{dosen, "/api/v1/ketersediaan/saya?jenis=semifinal", "jenis"},
		{koor, "/api/v1/ketersediaan?jenis=proposal", "kode_dosen"},
		{koor, "/api/v1/ketersediaan?kode_dosen=D01", "jenis"},
	} {
		w := call(t, h, "GET", c.path, c.tok, nil)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"`+c.field+`"`) {
			t.Errorf("%s: status %d: %s", c.path, w.Code, w.Body.String())
		}
	}
	if w := call(t, h, "PUT", "/api/v1/ketersediaan/saya/semifinal", dosen, map[string]any{"blok": []blokJSON{}}); w.Code != http.StatusNotFound {
		t.Errorf("unknown jenis in path: status %d", w.Code)
	}
}

func TestLecturerAvailabilityForCoordinator(t *testing.T) {
	s, _ := newTestServer(t)
	putBlocks(t, s, tokenFor(t, s, "D01", "dosen"), blok14("08:00", "09:00"))

	w := call(t, s.Handler(), "GET", "/api/v1/ketersediaan?kode_dosen=D01&jenis=proposal", tokenFor(t, s, "KOOR1", "koordinator"), nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"kode_dosen":"D01"`) || !strings.Contains(w.Body.String(), `"mulai":"2026-12-14T08:00:00+07:00"`) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestAvailabilityRoles(t *testing.T) {
	s, _ := newTestServer(t)
	toks := map[string]string{
		"mahasiswa":   tokenFor(t, s, "5025231009", "mahasiswa"),
		"dosen":       tokenFor(t, s, "D09", "dosen"),
		"mitra":       tokenFor(t, s, "MTR-009", "mitra"),
		"koordinator": tokenFor(t, s, "KOOR1", "koordinator"),
	}
	routes := []struct {
		method, path string
		body         any
		allowed      string
	}{
		{"GET", "/api/v1/ketersediaan/saya?jenis=proposal", nil, "dosen"},
		{"PUT", "/api/v1/ketersediaan/saya/proposal", map[string]any{"blok": []blokJSON{}}, "dosen"},
		{"GET", "/api/v1/ketersediaan?kode_dosen=D01&jenis=proposal", nil, "koordinator"},
	}
	for peran, tok := range toks {
		for _, rt := range routes {
			w := call(t, s.Handler(), rt.method, rt.path, tok, rt.body)
			want := http.StatusForbidden
			if peran == rt.allowed {
				want = http.StatusOK
			}
			if w.Code != want {
				t.Errorf("%s %s %s: status %d, want %d", peran, rt.method, rt.path, w.Code, want)
			}
		}
	}
}

func putRoomBlocks(t *testing.T, s *Server, tok, kode string, blocks ...blokJSON) *httptest.ResponseRecorder {
	t.Helper()
	if blocks == nil {
		blocks = []blokJSON{}
	}
	return call(t, s.Handler(), "PUT", "/api/v1/ruang/"+kode+"/ketersediaan", tok, map[string]any{"blok": blocks})
}

func getRoomBlocks(t *testing.T, s *Server, tok string) []blokJSON {
	t.Helper()
	w := call(t, s.Handler(), "GET", "/api/v1/ruang/IF-101/ketersediaan", tok, nil)
	var b struct {
		KodeRuang string     `json:"kode_ruang"`
		Blok      []blokJSON `json:"blok"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil || w.Code != http.StatusOK || b.KodeRuang != "IF-101" || b.Blok == nil {
		t.Fatalf("GET status %d: %s", w.Code, w.Body.String())
	}
	return b.Blok
}

func TestRoomAvailabilityRoundTrip(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	expectBlocks(t, getRoomBlocks(t, s, tok))

	monday := blokJSON{"2027-03-01T08:00:00+07:00", "2027-03-01T12:00:00+07:00"}
	if w := putRoomBlocks(t, s, tok, "IF-101", blok14("13:00", "14:00"), blok14("08:00", "09:00"), blok14("09:00", "10:00"), monday); w.Code != http.StatusOK {
		t.Fatalf("PUT status %d: %s", w.Code, w.Body.String())
	}
	expectBlocks(t, getRoomBlocks(t, s, tok), blok14("08:00", "10:00"), blok14("13:00", "14:00"), monday)
}

func TestRoomAvailabilityUnknownRoom(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	for _, w := range []*httptest.ResponseRecorder{
		call(t, s.Handler(), "GET", "/api/v1/ruang/R-404/ketersediaan", tok, nil),
		putRoomBlocks(t, s, tok, "R-404", blok14("08:00", "09:00")),
	} {
		if w.Code != http.StatusNotFound || errorCode(t, w) != "TIDAK_DITEMUKAN" {
			t.Errorf("status %d: %s", w.Code, w.Body.String())
		}
	}
}

func TestRoomAvailabilityValidation(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := putRoomBlocks(t, s, tok, "IF-101", blok14("19:30", "20:30"))
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"blok[0]"`) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	w = call(t, s.Handler(), "PUT", "/api/v1/ruang/IF-101/ketersediaan", tok, `{}`)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"blok":"wajib diisi"`) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestRoomAvailabilityInUse(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	createAccount(t, d, "D01", "dosen", false)
	putRoomBlocks(t, s, tok, "IF-101", blok14("08:00", "12:00"))
	id := scheduleWithPanel(t, d, "09:00", "09:30", "terjadwal", "D01")

	w := putRoomBlocks(t, s, tok, "IF-101", blok14("10:00", "12:00"))
	if w.Code != http.StatusConflict || errorCode(t, w) != "KETERSEDIAAN_DIPAKAI" || !strings.Contains(w.Body.String(), `"jadwal_id":`+strconv.FormatInt(id, 10)) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	expectBlocks(t, getRoomBlocks(t, s, tok), blok14("08:00", "12:00"))
}

func TestRoomAvailabilityRoles(t *testing.T) {
	s, _ := newTestServer(t)
	ids := map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"}
	for peran, id := range ids {
		tok := tokenFor(t, s, id, peran)
		for _, w := range []*httptest.ResponseRecorder{
			call(t, s.Handler(), "GET", "/api/v1/ruang/IF-101/ketersediaan", tok, nil),
			putRoomBlocks(t, s, tok, "IF-101"),
		} {
			if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
				t.Errorf("%s: status %d", peran, w.Code)
			}
		}
	}
}

func memberToken(t *testing.T, s *Server, d *sql.DB) string {
	t.Helper()
	createAccount(t, d, "D01", "dosen", false)
	tok := tokenFor(t, s, "5025231009", "mahasiswa")
	_, err := d.Exec(`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', 'D01');
		INSERT INTO anggota_kelompok (kode_kelompok, nrp) VALUES ('CP-2026-1-01', '5025231009')`)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func putGroupBlocks(t *testing.T, s *Server, tok string, blocks ...blokJSON) *httptest.ResponseRecorder {
	t.Helper()
	if blocks == nil {
		blocks = []blokJSON{}
	}
	return call(t, s.Handler(), "PUT", "/api/v1/kelompok/saya/ketersediaan/proposal", tok, map[string]any{"blok": blocks})
}

func getGroupBlocks(t *testing.T, s *Server, tok, path string) []blokJSON {
	t.Helper()
	w := call(t, s.Handler(), "GET", path, tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s status %d: %s", path, w.Code, w.Body.String())
	}
	var b struct {
		KodeKelompok string     `json:"kode_kelompok"`
		Jenis        string     `json:"jenis"`
		Blok         []blokJSON `json:"blok"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil || b.KodeKelompok != "CP-2026-1-01" || b.Jenis != "proposal" || b.Blok == nil {
		t.Fatalf("body %s: %v", w.Body.String(), err)
	}
	return b.Blok
}

const myGroupPath = "/api/v1/kelompok/saya/ketersediaan/proposal"

func TestMyGroupAvailabilityRoundTrip(t *testing.T) {
	s, d := newTestServer(t)
	tok := memberToken(t, s, d)

	if w := putGroupBlocks(t, s, tok, blok14("08:00", "10:00"), blok14("10:00", "12:00")); w.Code != http.StatusOK {
		t.Fatalf("PUT status %d: %s", w.Code, w.Body.String())
	}
	expectBlocks(t, getGroupBlocks(t, s, tok, myGroupPath), blok14("08:00", "12:00"))
}

func TestMyGroupAvailabilityNoGroup(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "5025231009", "mahasiswa")

	for _, w := range []*httptest.ResponseRecorder{
		call(t, s.Handler(), "GET", myGroupPath, tok, nil),
		putGroupBlocks(t, s, tok),
	} {
		if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
			t.Errorf("status %d: %s", w.Code, w.Body.String())
		}
	}
}

func TestMyGroupAvailabilityValidation(t *testing.T) {
	s, d := newTestServer(t)
	tok := memberToken(t, s, d)

	if w := putGroupBlocks(t, s, tok, blok14("06:00", "08:00")); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("outside work hours: status %d: %s", w.Code, w.Body.String())
	}
	if w := call(t, s.Handler(), "PUT", myGroupPath, tok, `{}`); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"blok":"wajib diisi"`) {
		t.Errorf("missing blok: status %d: %s", w.Code, w.Body.String())
	}
	for _, method := range []string{"GET", "PUT"} {
		if w := call(t, s.Handler(), method, "/api/v1/kelompok/saya/ketersediaan/xyz", tok, map[string]any{"blok": []blokJSON{}}); w.Code != http.StatusNotFound {
			t.Errorf("%s unknown jenis: status %d", method, w.Code)
		}
	}
	expectBlocks(t, getGroupBlocks(t, s, tok, myGroupPath))
}

func TestMyGroupAvailabilityInUse(t *testing.T) {
	s, d := newTestServer(t)
	tok := memberToken(t, s, d)
	putGroupBlocks(t, s, tok, blok14("08:00", "12:00"))
	id := scheduleWithPanel(t, d, "09:00", "10:00", "terjadwal", "D01")

	w := putGroupBlocks(t, s, tok, blok14("10:00", "12:00"))
	if w.Code != http.StatusConflict || errorCode(t, w) != "KETERSEDIAAN_DIPAKAI" || !strings.Contains(w.Body.String(), `"jadwal_id":`+strconv.FormatInt(id, 10)) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	expectBlocks(t, getGroupBlocks(t, s, tok, myGroupPath), blok14("08:00", "12:00"))

	if w := putGroupBlocks(t, s, tok); w.Code != http.StatusOK {
		t.Fatalf("clearing: status %d: %s", w.Code, w.Body.String())
	}
}

func TestGroupAvailabilityForCoordinator(t *testing.T) {
	s, d := newTestServer(t)
	putGroupBlocks(t, s, memberToken(t, s, d), blok14("08:00", "12:00"))
	koor := tokenFor(t, s, "KOOR1", "koordinator")

	expectBlocks(t, getGroupBlocks(t, s, koor, "/api/v1/kelompok/CP-2026-1-01/ketersediaan?jenis=proposal"), blok14("08:00", "12:00"))
	if w := call(t, s.Handler(), "GET", "/api/v1/kelompok/CP-2026-1-01/ketersediaan?jenis=x", koor, nil); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad jenis: status %d", w.Code)
	}
	if w := call(t, s.Handler(), "GET", "/api/v1/kelompok/CP-2026-1-99/ketersediaan?jenis=proposal", koor, nil); w.Code != http.StatusNotFound {
		t.Errorf("unknown group: status %d", w.Code)
	}
}

func TestGroupAvailabilityRoles(t *testing.T) {
	s, d := newTestServer(t)
	toks := map[string]string{
		"mahasiswa":   memberToken(t, s, d),
		"dosen":       tokenFor(t, s, "D09", "dosen"),
		"mitra":       tokenFor(t, s, "MTR-009", "mitra"),
		"koordinator": tokenFor(t, s, "KOOR1", "koordinator"),
	}
	routes := []struct {
		method, path string
		body         any
		allowed      string
	}{
		{"GET", myGroupPath, nil, "mahasiswa"},
		{"PUT", myGroupPath, map[string]any{"blok": []blokJSON{}}, "mahasiswa"},
		{"GET", "/api/v1/kelompok/CP-2026-1-01/ketersediaan?jenis=proposal", nil, "koordinator"},
	}
	for peran, tok := range toks {
		for _, rt := range routes {
			w := call(t, s.Handler(), rt.method, rt.path, tok, rt.body)
			want := http.StatusForbidden
			if peran == rt.allowed {
				want = http.StatusOK
			}
			if w.Code != want {
				t.Errorf("%s %s %s: status %d, want %d", peran, rt.method, rt.path, w.Code, want)
			}
		}
	}
}
