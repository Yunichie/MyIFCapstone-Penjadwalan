package http

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPanicBecomes500(t *testing.T) {
	h := recoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("aduh") }))
	w := call(t, h, "GET", "/panik", "", nil)
	if w.Code != 500 || errorCode(t, w) != "KESALAHAN_INTERNAL" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestLogRequests(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })
	h := logRequests(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))

	call(t, h, "POST", "/api/v1/auth/masuk?x=1", "token-rahasia", `{"kata_sandi":"rahasia"}`)
	line := buf.String()
	if !strings.Contains(line, "POST /api/v1/auth/masuk 418 ") {
		t.Fatalf("log = %q", line)
	}
	if strings.Contains(line, "rahasia") || strings.Contains(line, "x=1") {
		t.Fatalf("log leaks request data: %q", line)
	}
}

func TestCORS(t *testing.T) {
	h := cors([]string{"http://fe.test"}, http.NotFoundHandler())
	cases := []struct {
		name, method, origin string
		preflight            bool
		status               int
		allowed              bool
	}{
		{"allowed origin", "GET", "http://fe.test", false, 404, true},
		{"other origin", "GET", "http://jahat.test", false, 404, false},
		{"preflight allowed", "OPTIONS", "http://fe.test", true, 204, true},
		{"preflight other", "OPTIONS", "http://jahat.test", true, 204, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(c.method, "/api/v1/x", nil)
			req.Header.Set("Origin", c.origin)
			if c.preflight {
				req.Header.Set("Access-Control-Request-Method", "POST")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != c.status {
				t.Fatalf("status = %d, want %d", w.Code, c.status)
			}
			got := w.Header().Get("Access-Control-Allow-Origin")
			if c.allowed && (got != c.origin || w.Header().Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" ||
				w.Header().Get("Access-Control-Allow-Methods") != "GET, POST, PUT, PATCH, OPTIONS" || w.Header().Get("Vary") != "Origin" ||
				w.Header().Get("Access-Control-Expose-Headers") != "Retry-After, Content-Disposition") {
				t.Fatalf("headers = %v", w.Header())
			}
			if !c.allowed && got != "" {
				t.Fatalf("Access-Control-Allow-Origin = %q for unknown origin", got)
			}
		})
	}
}
