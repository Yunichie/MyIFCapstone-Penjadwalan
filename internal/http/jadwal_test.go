package http

import (
	"encoding/json"
	"fmt"
	"testing"
)

const jadwalFixtures = `
INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
  ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'x'),
  ('D02', 'dosen', 'Dosen Dua', 'd02@contoh.test', 'x');
INSERT INTO kelompok VALUES ('CP-2026-1-01', 'Kelompok Satu', 'D01');
INSERT INTO ketersediaan_dosen (kode_dosen, jenis, rentang) VALUES
  ('D01', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)'),
  ('D02', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)');`

func scheduleBody() map[string]any {
	return map[string]any{
		"kode_kelompok": "CP-2026-1-01",
		"jenis":         "proposal",
		"kode_ruang":    "IF-101",
		"mulai":         "2026-12-14T09:00:00+07:00",
		"panel":         []string{"D01", "D02"},
	}
}

func TestScheduleHTTP(t *testing.T) {
	s, d := newTestServer(t)
	if _, err := d.Exec(jadwalFixtures); err != nil {
		t.Fatal(err)
	}
	koor := tokenFor(t, s, "KOOR1", "koordinator")
	dosen := tokenFor(t, s, "D09", "dosen")
	body := scheduleBody()
	h := s.Handler()

	if w := call(t, h, "POST", "/api/v1/jadwal", "", body); w.Code != 401 || errorCode(t, w) != "TIDAK_TERAUTENTIKASI" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", dosen, body); w.Code != 403 || errorCode(t, w) != "DILARANG" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", koor, body); w.Code != 201 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", koor, body); w.Code != 409 || errorCode(t, w) != "BENTROK_RUANG" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	body["mulai"] = "2026-12-14T09:15:00+07:00"
	if w := call(t, h, "POST", "/api/v1/jadwal", koor, body); w.Code != 422 || errorCode(t, w) != "VALIDASI_GAGAL" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", koor, `{"mulai":"bukan-waktu"}`); w.Code != 400 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestMoveCancelHTTP(t *testing.T) {
	s, d := newTestServer(t)
	if _, err := d.Exec(jadwalFixtures); err != nil {
		t.Fatal(err)
	}
	koor := tokenFor(t, s, "KOOR1", "koordinator")
	dosen := tokenFor(t, s, "D09", "dosen")
	h := s.Handler()

	w := call(t, h, "POST", "/api/v1/jadwal", koor, scheduleBody())
	var j struct {
		ID      int64  `json:"id"`
		Selesai string `json:"selesai"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &j); w.Code != 201 || err != nil {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	path := fmt.Sprintf("/api/v1/jadwal/%d", j.ID)

	pindah := map[string]any{"mulai": "2026-12-14T10:00:00+07:00"}
	for _, tok := range []string{"", dosen} {
		if w := call(t, h, "PATCH", path, tok, pindah); w.Code != 401 && w.Code != 403 {
			t.Fatalf("PATCH token %q: got %d %s", tok, w.Code, w.Body.String())
		}
		if w := call(t, h, "POST", path+"/batal", tok, nil); w.Code != 401 && w.Code != 403 {
			t.Fatalf("batal token %q: got %d %s", tok, w.Code, w.Body.String())
		}
	}

	w = call(t, h, "PATCH", path, koor, pindah)
	if err := json.Unmarshal(w.Body.Bytes(), &j); w.Code != 200 || err != nil || j.Selesai != "2026-12-14T10:30:00+07:00" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "PATCH", path, koor, map[string]any{}); w.Code != 422 || errorCode(t, w) != "VALIDASI_GAGAL" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "PATCH", path, koor, map[string]any{"warna": "x"}); w.Code != 400 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "PATCH", "/api/v1/jadwal/abc", koor, pindah); w.Code != 404 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal/0/batal", koor, nil); w.Code != 404 || errorCode(t, w) != "TIDAK_DITEMUKAN" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}

	w = call(t, h, "POST", path+"/batal", koor, nil)
	if err := json.Unmarshal(w.Body.Bytes(), &j); w.Code != 200 || err != nil || j.Status != "dibatalkan" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", path+"/batal", koor, nil); w.Code != 409 || errorCode(t, w) != "JADWAL_DIBATALKAN" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "PATCH", path, koor, pindah); w.Code != 409 || errorCode(t, w) != "JADWAL_DIBATALKAN" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestFreeSlotsHTTP(t *testing.T) {
	s, d := newTestServer(t)
	if _, err := d.Exec(jadwalFixtures); err != nil {
		t.Fatal(err)
	}
	koor := tokenFor(t, s, "KOOR1", "koordinator")
	dosen := tokenFor(t, s, "D09", "dosen")
	h := s.Handler()
	url := "/api/v1/jadwal/slot-kosong?kode_kelompok=CP-2026-1-01&jenis=proposal&tanggal=2026-12-14"

	if w := call(t, h, "GET", url+"&panel=D01,D02", "", nil); w.Code != 401 || errorCode(t, w) != "TIDAK_TERAUTENTIKASI" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "GET", url+"&panel=D01,D02", dosen, nil); w.Code != 403 || errorCode(t, w) != "DILARANG" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	w := call(t, h, "GET", url+"&panel=D01,D02", koor, nil)
	var b struct {
		Slot []struct {
			KodeRuang string `json:"kode_ruang"`
			Mulai     string `json:"mulai"`
		} `json:"slot"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); w.Code != 200 || err != nil || len(b.Slot) != 52 ||
		b.Slot[0].KodeRuang != "IF-101" || b.Slot[0].Mulai != "2026-12-14T07:00:00+07:00" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "GET", url, koor, nil); w.Code != 422 || errorCode(t, w) != "VALIDASI_GAGAL" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", koor, scheduleBody()); w.Code != 201 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "GET", url+"&panel=D01,D02", koor, nil); w.Code != 409 || errorCode(t, w) != "KELOMPOK_SUDAH_TERJADWAL" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
