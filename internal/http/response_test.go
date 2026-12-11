package http

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

func decode(body string) error {
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	var dst struct {
		Nama string `json:"nama"`
	}
	return decodeJSON(httptest.NewRecorder(), r, &dst)
}

func expectBadRequest(t *testing.T, err error) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Code != "PERMINTAAN_RUSAK" {
		t.Fatalf("err = %v, want PERMINTAAN_RUSAK", err)
	}
}

func TestDecodeJSON(t *testing.T) {
	if err := decode(`{"nama":"x"}`); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeJSONUnknownField(t *testing.T) { expectBadRequest(t, decode(`{"nama":"x","lain":1}`)) }
func TestDecodeJSONTwoValues(t *testing.T)    { expectBadRequest(t, decode(`{}{}`)) }
func TestDecodeJSONMalformed(t *testing.T)    { expectBadRequest(t, decode(`{"nama":`)) }
func TestDecodeJSONEmpty(t *testing.T)        { expectBadRequest(t, decode(``)) }

func TestDecodeJSONTooLarge(t *testing.T) {
	expectBadRequest(t, decode(`{"nama":"`+strings.Repeat("a", 1<<20)+`"}`))
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, httptest.NewRequest("GET", "/", nil), apperr.Validation(map[string]string{"nama": "wajib diisi"}))
	if w.Code != 422 {
		t.Fatalf("status = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	want := `{"error":{"kode":"VALIDASI_GAGAL","pesan":"Masukan tidak valid","detail":{"nama":"wajib diisi"}}}`
	if got := strings.TrimSpace(w.Body.String()); got != want {
		t.Fatalf("body = %s", got)
	}
}

func TestWriteErrorWithoutDetail(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, httptest.NewRequest("GET", "/", nil), apperr.NotFound("x"))
	if got := strings.TrimSpace(w.Body.String()); got != `{"error":{"kode":"TIDAK_DITEMUKAN","pesan":"x"}}` {
		t.Fatalf("body = %s", got)
	}
}

func TestWriteErrorInternal(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, httptest.NewRequest("GET", "/", nil), errors.New("pq: rahasia"))
	if w.Code != 500 || errorCode(t, w) != "KESALAHAN_INTERNAL" || strings.Contains(w.Body.String(), "rahasia") {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestOptional(t *testing.T) {
	var b struct {
		A optional[int] `json:"a"`
		B optional[int] `json:"b"`
		C optional[int] `json:"c"`
	}
	r := httptest.NewRequest("PATCH", "/", strings.NewReader(`{"a":5,"b":null}`))
	if err := decodeJSON(httptest.NewRecorder(), r, &b); err != nil {
		t.Fatal(err)
	}
	if !b.A.Set || b.A.Value == nil || *b.A.Value != 5 {
		t.Errorf("a = %+v", b.A)
	}
	if !b.B.Set || b.B.Value != nil {
		t.Errorf("b = %+v", b.B)
	}
	if b.C.Set {
		t.Errorf("c = %+v", b.C)
	}
	r = httptest.NewRequest("PATCH", "/", strings.NewReader(`{"a":"x"}`))
	expectBadRequest(t, decodeJSON(httptest.NewRecorder(), r, &b))
}
