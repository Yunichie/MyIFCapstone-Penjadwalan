package http

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

// Accounts D01, D02, 5025000001, 5025000002, KOOR1 and MTR-001 are created by tokenFor before this fixture.
const remindersFixtures = `
INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES
  ('CP-2026-1-01', 'Kelompok Satu', 'D01'),
  ('CP-2026-1-02', 'Kelompok Dua', 'D02'),
  ('CP-2026-1-03', 'Kelompok Tiga', 'D01'),
  ('CP-2026-1-04', 'Kelompok Empat', 'D01');
INSERT INTO anggota_kelompok (kode_kelompok, nrp) VALUES
  ('CP-2026-1-01', '5025000001');`

// testNow is Monday 2026-12-07 10:00 WIB, so the next working day is Tuesday 2026-12-08.
func TestRemindersHTTP(t *testing.T) {
	s, d := newTestServer(t)
	lecturer := tokenFor(t, s, "D01", "dosen")
	lecturer2 := tokenFor(t, s, "D02", "dosen")
	student := tokenFor(t, s, "5025000001", "mahasiswa")
	noGroup := tokenFor(t, s, "5025000002", "mahasiswa")
	coordinator := tokenFor(t, s, "KOOR1", "koordinator")
	partner := tokenFor(t, s, "MTR-001", "mitra")
	if _, err := d.Exec(remindersFixtures); err != nil {
		t.Fatal(err)
	}

	early := insertMySchedule(t, s, "CP-2026-1-01", "proposal", "IF-101", "[2026-12-08 07:00+07, 2026-12-08 07:30+07)", "D01", "D02")
	late := insertMySchedule(t, s, "CP-2026-1-01", "akhir", "IF-101", "[2026-12-08 19:00+07, 2026-12-08 20:00+07)", "D01", "D02")
	otherGroup := insertMySchedule(t, s, "CP-2026-1-02", "proposal", "IF-102", "[2026-12-08 09:00+07, 2026-12-08 09:30+07)", "D02")
	insertMySchedule(t, s, "CP-2026-1-03", "akhir", "IF-102", "[2026-12-07 13:00+07, 2026-12-07 14:00+07)", "D01") // today
	insertMySchedule(t, s, "CP-2026-1-04", "akhir", "IF-101", "[2026-12-09 07:00+07, 2026-12-09 08:00+07)", "D01") // day after
	cancelled := insertMySchedule(t, s, "CP-2026-1-03", "proposal", "IF-102", "[2026-12-08 10:00+07, 2026-12-08 11:00+07)", "D01")
	if _, err := d.Exec(`UPDATE jadwal SET status = 'dibatalkan' WHERE id = $1`, cancelled); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()

	t.Run("authorization", func(t *testing.T) {
		if w := call(t, h, "GET", "/api/v1/pengingat", "", nil); w.Code != http.StatusUnauthorized || errorCode(t, w) != "TIDAK_TERAUTENTIKASI" {
			t.Fatalf("no token: %d %s", w.Code, w.Body.String())
		}
		for role, tok := range map[string]string{"koordinator": coordinator, "mitra": partner} {
			if w := call(t, h, "GET", "/api/v1/pengingat", tok, nil); w.Code != http.StatusForbidden || errorCode(t, w) != "DILARANG" {
				t.Errorf("%s: %d %s", role, w.Code, w.Body.String())
			}
		}
	})

	cases := []struct {
		name, tok, query string
		want             []int64
	}{
		{"lecturer: next working day only, ordered, cancelled excluded", lecturer, "", []int64{early, late}},
		{"student sees own group only", student, "", []int64{early, late}},
		{"student without group", noGroup, "", []int64{}},
		{"identity parameters are ignored", student, "?nrp=5025000002&kode_dosen=D02", []int64{early, late}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := call(t, h, "GET", "/api/v1/pengingat"+c.query, c.tok, nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d: %s", w.Code, w.Body.String())
			}
			if got := scheduleIDs(decodeMySchedules(t, w.Body.Bytes())); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("ids = %v, want %v", got, c.want)
			}
		})
	}

	t.Run("D02 sees every panel session that day", func(t *testing.T) {
		w := call(t, h, "GET", "/api/v1/pengingat", lecturer2, nil)
		if got := scheduleIDs(decodeMySchedules(t, w.Body.Bytes())); !reflect.DeepEqual(got, []int64{early, otherGroup, late}) {
			t.Fatalf("ids = %v", got)
		}
	})

	t.Run("times in WIB", func(t *testing.T) {
		w := call(t, h, "GET", "/api/v1/pengingat", student, nil)
		body := w.Body.String()
		for _, want := range []string{`"mulai":"2026-12-08T07:00:00+07:00"`, `"selesai":"2026-12-08T07:30:00+07:00"`} {
			if !strings.Contains(body, want) {
				t.Fatalf("body %s lacks %s", body, want)
			}
		}
	})
}

// On Friday and over the weekend the reminder covers the coming Monday.
func TestRemindersWeekend(t *testing.T) {
	s, d := newTestServer(t)
	tokenFor(t, s, "D01", "dosen")
	createAccount(t, d, "D02", "dosen", false)            // pembimbing CP-2026-1-02 in remindersFixtures
	createAccount(t, d, "5025000001", "mahasiswa", false) // anggota CP-2026-1-01 in remindersFixtures
	if _, err := d.Exec(remindersFixtures); err != nil {
		t.Fatal(err)
	}
	senin := insertMySchedule(t, s, "CP-2026-1-02", "akhir", "IF-101", "[2026-12-14 09:00+07, 2026-12-14 10:00+07)", "D01")
	insertMySchedule(t, s, "CP-2026-1-03", "akhir", "IF-102", "[2026-12-12 09:00+07, 2026-12-12 10:00+07)", "D01") // Saturday

	cases := []struct {
		name string
		now  time.Time
		want []int64
	}{
		{"Friday", time.Date(2026, 12, 11, 15, 0, 0, 0, clock.WIB), []int64{senin}},
		{"Saturday", time.Date(2026, 12, 12, 8, 0, 0, 0, clock.WIB), []int64{senin}},
		{"Sunday night", time.Date(2026, 12, 13, 23, 0, 0, 0, clock.WIB), []int64{senin}},
		{"Monday", time.Date(2026, 12, 14, 8, 0, 0, 0, clock.WIB), []int64{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := New(d, testConfig(), func() time.Time { return c.now })
			tok, _, err := srv.auth.Issuer.Issue(auth.User{Identitas: "D01", Peran: "dosen"})
			if err != nil {
				t.Fatal(err)
			}
			w := call(t, srv.Handler(), "GET", "/api/v1/pengingat", tok, nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d: %s", w.Code, w.Body.String())
			}
			if got := scheduleIDs(decodeMySchedules(t, w.Body.Bytes())); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("ids = %v, want %v", got, c.want)
			}
		})
	}
}
