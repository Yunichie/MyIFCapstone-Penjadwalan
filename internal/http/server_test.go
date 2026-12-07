package http

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnknownRoute(t *testing.T) {
	w := call(t, New(nil, testConfig(), nil).Handler(), "GET", "/api/v1/tidak-ada", "", nil)
	if w.Code != 404 || errorCode(t, w) != "TIDAK_DITEMUKAN" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestRoutes(t *testing.T) {
	s := New(nil, testConfig(), nil)
	for _, r := range s.Routes() {
		if r == "GET /healthz" {
			return
		}
	}
	t.Fatalf("Routes() = %v, missing GET /healthz", s.Routes())
}

type fakePinger struct{ err error }

func (f fakePinger) PingContext(context.Context) error { return f.err }

func TestHealth(t *testing.T) {
	cases := []struct {
		err    error
		status int
		body   string
	}{
		{nil, 200, `{"status":"ok","db":"ok"}`},
		{errors.New("down"), 503, `{"status":"gagal","db":"tidak_terjangkau"}`},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		health(fakePinger{c.err})(w, httptest.NewRequest("GET", "/healthz", nil))
		if w.Code != c.status || strings.TrimSpace(w.Body.String()) != c.body {
			t.Fatalf("got %d %s, want %d %s", w.Code, w.Body.String(), c.status, c.body)
		}
	}
}

func TestHealthRealDB(t *testing.T) {
	s, _ := newTestServer(t)
	w := call(t, s.Handler(), "GET", "/healthz", "", nil)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"status":"ok","db":"ok"}` {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
