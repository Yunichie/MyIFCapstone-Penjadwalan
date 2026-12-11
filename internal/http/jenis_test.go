package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func validJenis() map[string]any {
	return map[string]any{"jendela_mulai": "2026-12-07", "jendela_selesai": "2026-12-18", "durasi_menit": 30, "panel_min": 2, "panel_maks": 3}
}

func insertSchedule(t *testing.T, d *sql.DB, jenis, status string) {
	t.Helper()
	_, err := d.Exec(`
		INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('DPB', 'dosen', 'D', 'd@contoh.test', 'h') ON CONFLICT DO NOTHING;
		INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ('CP-2026-1-01', 'Satu', 'DPB') ON CONFLICT DO NOTHING;`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Exec(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang, status)
		VALUES ('CP-2026-1-01', $1, 'IF-101', tstzrange('2026-12-14 09:00+07', '2026-12-14 09:30+07', '[)'), $2)`, jenis, status)
	if err != nil {
		t.Fatal(err)
	}
}

func TestListJenisSidangRoles(t *testing.T) {
	s, _ := newTestServer(t)
	ids := map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "koordinator": "KOOR1", "mitra": "MTR-009"}
	for peran, id := range ids {
		w := call(t, s.Handler(), "GET", "/api/v1/jenis-sidang", tokenFor(t, s, id, peran), nil)
		if peran == "mitra" {
			if w.Code != http.StatusForbidden {
				t.Errorf("mitra: status %d", w.Code)
			}
			continue
		}
		var body struct{ Data []jenisBody }
		json.Unmarshal(w.Body.Bytes(), &body)
		if w.Code != http.StatusOK || len(body.Data) != 2 || body.Data[0].Kode != "proposal" || body.Data[0].JendelaMulai != "2026-12-14" {
			t.Errorf("%s: status %d: %s", peran, w.Code, w.Body.String())
		}
	}
}

func TestPutJenisSidang(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	h := s.Handler()

	w := call(t, h, "PUT", "/api/v1/jenis-sidang/proposal", tok, validJenis())
	want := jenisBody{Kode: "proposal", JendelaMulai: "2026-12-07", JendelaSelesai: "2026-12-18", DurasiMenit: 30, PanelMin: 2, PanelMaks: 3}
	var got jenisBody
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}

	w = call(t, h, "GET", "/api/v1/jenis-sidang", tok, nil)
	if !strings.Contains(w.Body.String(), `"jendela_mulai":"2026-12-07"`) {
		t.Fatalf("not saved: %s", w.Body.String())
	}
}

func TestPutJenisSidangValidation(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	cases := []struct {
		field string
		value any
	}{
		{"durasi_menit", 45},
		{"durasi_menit", 0},
		{"panel_min", 0},
		{"panel_maks", 1},
		{"jendela_selesai", "2026-12-06"},
		{"jendela_mulai", "07-12-2026"},
		{"jendela_selesai", ""},
	}
	for _, c := range cases {
		body := validJenis()
		body[c.field] = c.value
		if c.field == "panel_maks" {
			body["panel_min"] = 2
		}
		w := call(t, s.Handler(), "PUT", "/api/v1/jenis-sidang/proposal", tok, body)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"`+c.field+`"`) {
			t.Errorf("%s=%v: status %d: %s", c.field, c.value, w.Code, w.Body.String())
		}
	}
}

func TestPutJenisSidangUnknown(t *testing.T) {
	s, _ := newTestServer(t)
	w := call(t, s.Handler(), "PUT", "/api/v1/jenis-sidang/semifinal", tokenFor(t, s, "KOOR1", "koordinator"), validJenis())
	if w.Code != http.StatusNotFound || errorCode(t, w) != "TIDAK_DITEMUKAN" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestPutJenisSidangDurationInUse(t *testing.T) {
	s, d := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")
	insertSchedule(t, d, "proposal", "terjadwal")

	body := validJenis()
	body["durasi_menit"] = 60
	w := call(t, s.Handler(), "PUT", "/api/v1/jenis-sidang/proposal", tok, body)
	if w.Code != http.StatusConflict || errorCode(t, w) != "JENIS_SUDAH_DIPAKAI" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}

	if w := call(t, s.Handler(), "PUT", "/api/v1/jenis-sidang/proposal", tok, validJenis()); w.Code != http.StatusOK {
		t.Fatalf("same durasi, new window: status %d: %s", w.Code, w.Body.String())
	}
}

func TestPutJenisSidangCancelledScheduleAllowsChange(t *testing.T) {
	s, d := newTestServer(t)
	insertSchedule(t, d, "proposal", "dibatalkan")

	body := validJenis()
	body["durasi_menit"] = 60
	if w := call(t, s.Handler(), "PUT", "/api/v1/jenis-sidang/proposal", tokenFor(t, s, "KOOR1", "koordinator"), body); w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestPutJenisSidangRoles(t *testing.T) {
	s, _ := newTestServer(t)
	ids := map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"}
	for peran, id := range ids {
		w := call(t, s.Handler(), "PUT", "/api/v1/jenis-sidang/proposal", tokenFor(t, s, id, peran), validJenis())
		if w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
			t.Errorf("%s: status %d", peran, w.Code)
		}
	}
}
