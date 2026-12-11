package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"
)

type loginBody struct {
	Token           string `json:"token"`
	Kedaluwarsa     string `json:"kedaluwarsa"`
	Peran           string `json:"peran"`
	WajibGantiSandi bool   `json:"wajib_ganti_sandi"`
}

func login(t *testing.T, h http.Handler, identitas, password string) (int, loginBody) {
	t.Helper()
	w := call(t, h, "POST", "/api/v1/auth/masuk", "", map[string]string{"identitas": identitas, "kata_sandi": password})
	var b loginBody
	if w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, b
}

// withProbe registers GET /api/v1/_uji behind requireAuth(roles...).
func withProbe(s *Server, roles ...string) http.Handler {
	s.handle("GET /api/v1/_uji", s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"identitas": userFrom(r.Context()).Identitas})
	}, roles...))
	return s.Handler()
}

func detailOf(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var b struct {
		Error struct {
			Detail map[string]any `json:"detail"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &b); err != nil {
		t.Fatal(err)
	}
	return b.Error.Detail
}

func TestLoginSuccess(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", true)
	code, b := login(t, s.Handler(), "D01", testPassword)
	if code != 200 || b.Token == "" || b.Peran != "dosen" || !b.WajibGantiSandi {
		t.Fatalf("got %d %+v", code, b)
	}
	if b.Kedaluwarsa != testNow.Add(2*time.Hour).Format(time.RFC3339) || b.Kedaluwarsa[len(b.Kedaluwarsa)-6:] != "+07:00" {
		t.Fatalf("kedaluwarsa = %q", b.Kedaluwarsa)
	}
}

func TestLoginFailureBodiesIdentical(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", false)
	h := s.Handler()
	wrong := call(t, h, "POST", "/api/v1/auth/masuk", "", map[string]string{"identitas": "D01", "kata_sandi": "salah-123"})
	unknown := call(t, h, "POST", "/api/v1/auth/masuk", "", map[string]string{"identitas": "D99", "kata_sandi": "salah-123"})
	if wrong.Code != 401 || unknown.Code != 401 || wrong.Body.String() != unknown.Body.String() {
		t.Fatalf("wrong = %d %s, unknown = %d %s", wrong.Code, wrong.Body, unknown.Code, unknown.Body)
	}
}

func TestLoginTooManyAttempts(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", false)
	h := s.Handler()
	for i := range 5 {
		if code, _ := login(t, h, "D01", "salah-123"); code != 401 {
			t.Fatalf("attempt %d = %d, want 401", i+1, code)
		}
	}
	w := call(t, h, "POST", "/api/v1/auth/masuk", "", map[string]string{"identitas": "D01", "kata_sandi": testPassword})
	if w.Code != 429 || errorCode(t, w) != "TERLALU_BANYAK_PERMINTAAN" {
		t.Fatalf("6th attempt = %d %s", w.Code, w.Body)
	}
	if n, err := strconv.Atoi(w.Header().Get("Retry-After")); err != nil || n <= 0 {
		t.Fatalf("Retry-After = %q", w.Header().Get("Retry-After"))
	}
}

func TestLoginIgnoresForwardedFor(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", false)
	h := s.Handler()
	for i := range 6 {
		req := newJSONRequest(t, "POST", "/api/v1/auth/masuk", map[string]string{"identitas": "D01", "kata_sandi": "salah-123"})
		req.Header.Set("X-Forwarded-For", "10.0.0."+strconv.Itoa(i))
		if w := serve(h, req); i == 5 && w.Code != 429 {
			t.Fatalf("6th attempt with a new X-Forwarded-For = %d, want 429", w.Code)
		}
	}
}

func TestLoginEmptyFields(t *testing.T) {
	s, _ := newTestServer(t)
	w := call(t, s.Handler(), "POST", "/api/v1/auth/masuk", "", map[string]string{"identitas": " ", "kata_sandi": ""})
	if w.Code != 422 {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
	if d := detailOf(t, w.Body.Bytes()); d["identitas"] == nil || d["kata_sandi"] == nil {
		t.Fatalf("detail = %v", d)
	}
}

func TestLoginUnknownField(t *testing.T) {
	s, _ := newTestServer(t)
	w := call(t, s.Handler(), "POST", "/api/v1/auth/masuk", "", `{"identitas":"D01","kata_sandi":"x","peran":"koordinator"}`)
	if w.Code != 400 || errorCode(t, w) != "PERMINTAAN_RUSAK" {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestMustChangePasswordBlocked(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", true)
	h := withProbe(s)
	_, b := login(t, h, "D01", testPassword)
	w := call(t, h, "GET", "/api/v1/_uji", b.Token, nil)
	if w.Code != 403 || errorCode(t, w) != "GANTI_SANDI_WAJIB" {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestChangePasswordThenAccess(t *testing.T) {
	s, d := newTestServer(t)
	createAccount(t, d, "D01", "dosen", true)
	h := withProbe(s)
	_, b := login(t, h, "D01", testPassword)

	w := call(t, h, "POST", "/api/v1/auth/ganti-sandi", b.Token, map[string]string{"kata_sandi_lama": testPassword, "kata_sandi_baru": "sandi-baru-123"})
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("ganti-sandi = %d %s", w.Code, w.Body)
	}
	if w := call(t, h, "GET", "/api/v1/_uji", b.Token, nil); w.Code != 200 {
		t.Fatalf("probe after change = %d %s", w.Code, w.Body)
	}
	if code, b := login(t, h, "D01", "sandi-baru-123"); code != 200 || b.WajibGantiSandi {
		t.Fatalf("login with new password = %d %+v", code, b)
	}
}

func TestChangePasswordWrongOld(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")
	w := call(t, s.Handler(), "POST", "/api/v1/auth/ganti-sandi", tok, map[string]string{"kata_sandi_lama": "salah-123", "kata_sandi_baru": "sandi-baru-123"})
	if w.Code != 422 || detailOf(t, w.Body.Bytes())["kata_sandi_lama"] != "salah" {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestChangePasswordSameAsInitial(t *testing.T) {
	s, _ := newTestServer(t)
	tok := tokenFor(t, s, "D01", "dosen")
	w := call(t, s.Handler(), "POST", "/api/v1/auth/ganti-sandi", tok, map[string]string{"kata_sandi_lama": testPassword, "kata_sandi_baru": s.cfg.InitialPassword})
	if w.Code != 422 || detailOf(t, w.Body.Bytes())["kata_sandi_baru"] == nil {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestChangePasswordNeedsToken(t *testing.T) {
	s, _ := newTestServer(t)
	w := call(t, s.Handler(), "POST", "/api/v1/auth/ganti-sandi", "", map[string]string{"kata_sandi_lama": "a", "kata_sandi_baru": "b"})
	if w.Code != 401 {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestUnauthenticated(t *testing.T) {
	s, d := newTestServer(t)
	h := withProbe(s)
	gone := tokenFor(t, s, "D02", "dosen")
	if _, err := d.Exec(`DELETE FROM akun WHERE identitas = 'D02'`); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*http.Request){
		"no token":     func(*http.Request) {},
		"broken token": func(r *http.Request) { r.Header.Set("Authorization", "Bearer bukan.token.jwt") },
		"not bearer":   func(r *http.Request) { r.Header.Set("Authorization", "Basic abc") },
		"deleted akun": func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+gone) },
	}
	for name, set := range cases {
		t.Run(name, func(t *testing.T) {
			req := newJSONRequest(t, "GET", "/api/v1/_uji", nil)
			set(req)
			w := serve(h, req)
			if w.Code != 401 || errorCode(t, w) != "TIDAK_TERAUTENTIKASI" {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
			if m := errorMessage(t, w); m != "Token tidak valid atau kedaluwarsa" {
				t.Fatalf("pesan = %q", m)
			}
		})
	}
}

func TestRoleForbidden(t *testing.T) {
	s, _ := newTestServer(t)
	h := withProbe(s, "koordinator")
	w := call(t, h, "GET", "/api/v1/_uji", tokenFor(t, s, "D01", "dosen"), nil)
	if w.Code != 403 || errorCode(t, w) != "DILARANG" {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
	if w := call(t, h, "GET", "/api/v1/_uji", tokenFor(t, s, "KOOR2", "koordinator"), nil); w.Code != 200 {
		t.Fatalf("koordinator got %d %s", w.Code, w.Body)
	}
}

func TestRoleFromDatabaseNotToken(t *testing.T) {
	s, d := newTestServer(t)
	h := withProbe(s, "koordinator")
	tok := tokenFor(t, s, "KOOR2", "koordinator")
	if _, err := d.Exec(`UPDATE akun SET peran = 'dosen' WHERE identitas = 'KOOR2'`); err != nil {
		t.Fatal(err)
	}
	if w := call(t, h, "GET", "/api/v1/_uji", tok, nil); w.Code != 403 {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}
