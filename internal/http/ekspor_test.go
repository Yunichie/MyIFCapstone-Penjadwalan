package http

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func TestExportSchedules(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", false)
	createAccount(t, d, "D04", "dosen", false)
	id := scheduleWithPanel(t, d, "09:00", "09:30", "terjadwal", "D04", "D01")
	if _, err := d.Exec(`UPDATE kelompok SET nama = '=HYPERLINK("x")'`); err != nil {
		t.Fatal(err)
	}

	w := call(t, s.Handler(), "GET", "/api/v1/jadwal/ekspor?jenis=proposal", tokenFor(t, s, "KOOR1", "koordinator"), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); cd != `attachment; filename="jadwal-proposal.csv"` {
		t.Errorf("Content-Disposition = %q", cd)
	}
	records, err := csv.NewReader(strings.NewReader(w.Body.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"id", "kode_kelompok", "nama_kelompok", "jenis", "kode_ruang", "mulai", "selesai", "panel", "status"},
		{strconv.FormatInt(id, 10), "CP-2026-1-01", `'=HYPERLINK("x")`, "proposal", "IF-101", "2026-12-14T09:00:00+07:00", "2026-12-14T09:30:00+07:00", "D01;D04", "terjadwal"},
	}
	if len(records) != len(want) || strings.Join(records[0], ",") != strings.Join(want[0], ",") || strings.Join(records[1], "|") != strings.Join(want[1], "|") {
		t.Fatalf("records = %q", records)
	}
}

func TestExportSchedulesIncludesCancelled(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", false)
	scheduleWithPanel(t, d, "09:00", "09:30", "dibatalkan", "D01")
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := call(t, s.Handler(), "GET", "/api/v1/jadwal/ekspor?jenis=proposal", tok, nil)
	if w.Code != http.StatusOK || !strings.HasSuffix(w.Body.String(), ",D01,dibatalkan\n") {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	w = call(t, s.Handler(), "GET", "/api/v1/jadwal/ekspor?jenis=akhir", tok, nil)
	if strings.Count(w.Body.String(), "\n") != 1 {
		t.Fatalf("akhir export should be header only: %q", w.Body.String())
	}
}

func TestExportSchedulesJenis(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	for _, path := range []string{"/api/v1/jadwal/ekspor", "/api/v1/jadwal/ekspor?jenis=semifinal"} {
		w := call(t, s.Handler(), "GET", path, tok, nil)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"jenis"`) {
			t.Errorf("%s: status %d: %s", path, w.Code, w.Body.String())
		}
	}
}

func TestExportSchedulesRoles(t *testing.T) {
	s, _ := newTestServer(t)
	for peran, id := range map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"} {
		w := call(t, s.Handler(), "GET", "/api/v1/jadwal/ekspor?jenis=proposal", tokenFor(t, s, id, peran), nil)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: status %d", peran, w.Code)
		}
	}
}
