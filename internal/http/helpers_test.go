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

// call sends body as-is when it is a string, otherwise as JSON.
func call(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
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
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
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
