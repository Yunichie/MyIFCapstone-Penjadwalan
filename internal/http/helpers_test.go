package http

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/config"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

var testNow = time.Date(2026, 12, 7, 10, 0, 0, 0, clock.WIB)

func testConfig() config.Config {
	return config.Config{
		Port:                "8111",
		InitialPassword:     "sandi-awal-uji",
		CoordinatorIdentity: "KOOR1",
		JWTSecret:           []byte(strings.Repeat("k", 32)),
		WorkHours:           clock.WorkHours{Start: 420, End: 1200},
		CORSOrigins:         []string{"http://fe.test"},
	}
}

func newTestServer(t *testing.T) (*Server, *sql.DB) {
	t.Helper()
	d := testdb.Open(t, "http")
	return New(d, testConfig(), func() time.Time { return testNow }), d
}

// newJSONRequest sends body as-is when it is a string, otherwise as JSON.
func newJSONRequest(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		r = strings.NewReader(b)
	default:
		buf, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(buf)
	}
	req := httptest.NewRequest(method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func serve(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func call(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	req := newJSONRequest(t, method, path, body)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return serve(h, req)
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var b struct {
		Error struct {
			Kode string `json:"kode"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatalf("body %q: %v", w.Body.String(), err)
	}
	return b.Error.Kode
}

func errorMessage(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var b struct {
		Error struct {
			Pesan string `json:"pesan"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatalf("body %q: %v", w.Body.String(), err)
	}
	return b.Error.Pesan
}

const testPassword = "sandi-uji-123"

func createAccount(t *testing.T, d *sql.DB, identitas, peran string, mustChange bool) {
	t.Helper()
	h, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Exec(`INSERT INTO akun (identitas, peran, nama, email, hash_sandi, wajib_ganti_sandi) VALUES ($1, $2, 'Uji', 'uji@contoh.test', $3, $4)`,
		identitas, peran, h, mustChange)
	if err != nil {
		t.Fatal(err)
	}
}

func tokenFor(t *testing.T, s *Server, identitas, peran string) string {
	t.Helper()
	createAccount(t, s.db, identitas, peran, false)
	tok, _, err := s.auth.Issuer.Issue(auth.User{Identitas: identitas, Peran: peran})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
