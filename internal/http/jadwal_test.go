package http

import "testing"

func TestJadwalkanHTTP(t *testing.T) {
	s, d := newTestServer(t)
	_, err := d.Exec(`
		INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
		  ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'x'),
		  ('D02', 'dosen', 'Dosen Dua', 'd02@contoh.test', 'x');
		INSERT INTO kelompok VALUES ('CP-2026-1-01', 'Kelompok Satu', 'D01');
		INSERT INTO ketersediaan_dosen (kode_dosen, jenis, rentang) VALUES
		  ('D01', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)'),
		  ('D02', 'proposal', '[2026-12-14 07:00+07, 2026-12-14 20:00+07)');`)
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]any{
		"kode_kelompok": "CP-2026-1-01",
		"jenis":         "proposal",
		"kode_ruang":    "IF-101",
		"mulai":         "2026-12-14T09:00:00+07:00",
		"panel":         []string{"D01", "D02"},
	}
	h := s.Handler()

	if w := call(t, h, "POST", "/api/v1/jadwal", "", body); w.Code != 201 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", "", body); w.Code != 409 || errorCode(t, w) != "BENTROK_RUANG" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	body["mulai"] = "2026-12-14T09:15:00+07:00"
	if w := call(t, h, "POST", "/api/v1/jadwal", "", body); w.Code != 422 || errorCode(t, w) != "VALIDASI_GAGAL" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w := call(t, h, "POST", "/api/v1/jadwal", "", `{"mulai":"bukan-waktu"}`); w.Code != 400 {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
