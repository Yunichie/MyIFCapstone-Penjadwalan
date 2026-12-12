package http

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Accounts D01, 5025000001, 5025000002, KOOR1 and MTR-001 are created by tokenFor before this fixture.
const mySchedulesFixtures = `
INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
  ('D02', 'dosen', 'Dosen Dua', 'd02@contoh.test', 'x');
INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES
  ('CP-2026-1-01', 'Kelompok Satu', 'D01'),
  ('CP-2026-1-02', 'Kelompok Dua', 'D02');
INSERT INTO anggota_kelompok (kode_kelompok, nrp) VALUES
  ('CP-2026-1-01', '5025000001');`

func insertMySchedule(t *testing.T, s *Server, group, jenis, room, rangeLit string, panel ...string) int64 {
	t.Helper()
	var id int64
	err := s.db.QueryRow(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang) VALUES ($1, $2, $3, $4::tstzrange) RETURNING id`,
		group, jenis, room, rangeLit).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	for _, lecturer := range panel {
		if _, err := s.db.Exec(`INSERT INTO panel_jadwal (jadwal_id, kode_dosen, rentang, status) SELECT id, $2, rentang, status FROM jadwal WHERE id = $1`, id, lecturer); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func decodeMySchedules(t *testing.T, body []byte) mySchedulesBody {
	t.Helper()
	var b mySchedulesBody
	if err := json.Unmarshal(body, &b); err != nil {
		t.Fatalf("body %q: %v", body, err)
	}
	return b
}

func scheduleIDs(b mySchedulesBody) []int64 {
	out := []int64{}
	for _, j := range b.Data {
		out = append(out, j.ID)
	}
	return out
}

func TestMySchedulesHTTP(t *testing.T) {
	s, d := newTestServer(t)
	lecturer := tokenFor(t, s, "D01", "dosen")
	student := tokenFor(t, s, "5025000001", "mahasiswa")
	noGroup := tokenFor(t, s, "5025000002", "mahasiswa")
	coordinator := tokenFor(t, s, "KOOR1", "koordinator")
	partner := tokenFor(t, s, "MTR-001", "mitra")
	if _, err := d.Exec(mySchedulesFixtures); err != nil {
		t.Fatal(err)
	}

	final := insertMySchedule(t, s, "CP-2026-1-01", "akhir", "IF-101", "[2027-01-11 09:00+07, 2027-01-11 10:00+07)", "D01", "D02")
	proposal := insertMySchedule(t, s, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-14 10:00+07, 2026-12-14 10:30+07)", "D01", "D02")
	insertMySchedule(t, s, "CP-2026-1-02", "proposal", "IF-102", "[2026-12-14 09:00+07, 2026-12-14 09:30+07)", "D02")
	cancelled := insertMySchedule(t, s, "CP-2026-1-02", "akhir", "IF-102", "[2027-01-12 09:00+07, 2027-01-12 10:00+07)", "D01", "D02")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, cancelled); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()

	t.Run("authorization", func(t *testing.T) {
		if w := call(t, h, "GET", "/api/v1/jadwal/saya", "", nil); w.Code != http.StatusUnauthorized || errorCode(t, w) != "TIDAK_TERAUTENTIKASI" {
			t.Fatalf("no token: %d %s", w.Code, w.Body.String())
		}
		for role, tok := range map[string]string{"koordinator": coordinator, "mitra": partner} {
			if w := call(t, h, "GET", "/api/v1/jadwal/saya", tok, nil); w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
				t.Errorf("%s: %d %s", role, w.Code, w.Body.String())
			}
		}
	})

	cases := []struct {
		name, tok, query string
		want             []int64
	}{
		{"lecturer all types, ordered by start, cancelled excluded", lecturer, "", []int64{proposal, final}},
		{"lecturer akhir only", lecturer, "?jenis=akhir", []int64{final}},
		{"student sees own group", student, "", []int64{proposal, final}},
		{"student proposal only", student, "?jenis=proposal", []int64{proposal}},
		{"student without group", noGroup, "", []int64{}},
		{"identity parameters are ignored", student, "?nrp=5025000002&kode_dosen=D02", []int64{proposal, final}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := call(t, h, "GET", "/api/v1/jadwal/saya"+c.query, c.tok, nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d: %s", w.Code, w.Body.String())
			}
			if got := scheduleIDs(decodeMySchedules(t, w.Body.Bytes())); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("ids = %v, want %v", got, c.want)
			}
		})
	}

	t.Run("response matches Jadwal schema", func(t *testing.T) {
		w := call(t, h, "GET", "/api/v1/jadwal/saya?jenis=proposal", student, nil)
		b := decodeMySchedules(t, w.Body.Bytes())
		if len(b.Data) != 1 {
			t.Fatalf("data = %+v", b.Data)
		}
		j := b.Data[0]
		if j.KodeKelompok != "CP-2026-1-01" || j.NamaKelompok != "Kelompok Satu" || j.Jenis != "proposal" ||
			j.KodeRuang != "IF-101" || j.Status != "terjadwal" || !reflect.DeepEqual(j.Panel, []string{"D01", "D02"}) {
			t.Fatalf("schedule = %+v", j)
		}
		body := w.Body.String()
		for _, want := range []string{`"mulai":"2026-12-14T10:00:00+07:00"`, `"selesai":"2026-12-14T10:30:00+07:00"`} {
			if !strings.Contains(body, want) {
				t.Errorf("body missing %s: %s", want, body)
			}
		}
	})

	t.Run("invalid jenis returns 422", func(t *testing.T) {
		for role, tok := range map[string]string{"dosen": lecturer, "mahasiswa": student} {
			w := call(t, h, "GET", "/api/v1/jadwal/saya?jenis=xyz", tok, nil)
			if w.Code != http.StatusUnprocessableEntity || errorCode(t, w) != "VALIDASI_GAGAL" {
				t.Errorf("%s: %d %s", role, w.Code, w.Body.String())
			}
		}
	})

	t.Run("empty result is still an array", func(t *testing.T) {
		w := call(t, h, "GET", "/api/v1/jadwal/saya", noGroup, nil)
		if !strings.Contains(w.Body.String(), `"data":[]`) {
			t.Fatalf("body = %s", w.Body.String())
		}
	})
}

func TestListSchedulesHTTP(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", false)
	createAccount(t, d, "D04", "dosen", false)
	id := scheduleWithPanel(t, d, "09:00", "09:30", "terjadwal", "D04", "D01")
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := call(t, s.Handler(), "GET", "/api/v1/jadwal?jenis=proposal&tanggal=2026-12-14&kode_ruang=IF-101", tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	want := `{"data":[{"id":` + strconv.FormatInt(id, 10) + `,"kode_kelompok":"CP-2026-1-01","nama_kelompok":"Satu","jenis":"proposal","kode_ruang":"IF-101",` +
		`"mulai":"2026-12-14T09:00:00+07:00","selesai":"2026-12-14T09:30:00+07:00","panel":["D01","D04"],"status":"terjadwal",`
	if !strings.HasPrefix(w.Body.String(), want) || !strings.HasSuffix(strings.TrimSpace(w.Body.String()), `],"halaman":1,"per_halaman":20,"total":1}`) {
		t.Fatalf("body = %s", w.Body.String())
	}

	for _, path := range []string{
		"/api/v1/jadwal?tanggal=2026-12-15",
		"/api/v1/jadwal?kode_ruang=IF-102",
		"/api/v1/jadwal?jenis=akhir",
		"/api/v1/jadwal?status=dibatalkan",
	} {
		w := call(t, s.Handler(), "GET", path, tok, nil)
		if w.Code != http.StatusOK || !strings.HasPrefix(w.Body.String(), `{"data":[],`) {
			t.Errorf("%s: status %d: %s", path, w.Code, w.Body.String())
		}
	}
}

func TestListSchedulesHTTPValidation(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "KOOR1", "koordinator")

	w := call(t, s.Handler(), "GET", "/api/v1/jadwal?jenis=semifinal&status=batal&tanggal=14-12-2026&halaman=0&per_halaman=101", tok, nil)
	if w.Code != http.StatusUnprocessableEntity || errorCode(t, w) != "VALIDASI_GAGAL" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var b struct {
		Error struct {
			Detail map[string]string `json:"detail"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"jenis", "status", "tanggal", "halaman", "per_halaman"} {
		if b.Error.Detail[f] == "" {
			t.Errorf("detail.%s missing: %s", f, w.Body.String())
		}
	}
}

func TestListSchedulesHTTPRoles(t *testing.T) {
	s, _ := newTestServer(t)
	for peran, id := range map[string]string{"mahasiswa": "5025231009", "dosen": "D09", "mitra": "MTR-009"} {
		w := call(t, s.Handler(), "GET", "/api/v1/jadwal", tokenFor(t, s, id, peran), nil)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: status %d", peran, w.Code)
		}
	}
	if w := call(t, s.Handler(), "GET", "/api/v1/jadwal", "", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("tanpa token: status %d", w.Code)
	}
}
