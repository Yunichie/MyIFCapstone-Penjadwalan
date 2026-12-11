package http

import (
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

func TestReadPage(t *testing.T) {
	cases := []struct {
		query         string
		page, perPage int
		detail        map[string]any
	}{
		{"", 1, 20, nil},
		{"?halaman=3&per_halaman=100", 3, 100, nil},
		{"?halaman=0", 0, 0, map[string]any{"halaman": "minimal 1"}},
		{"?halaman=abc&per_halaman=101", 0, 0, map[string]any{"halaman": "harus bilangan bulat", "per_halaman": "maksimal 100"}},
		{"?per_halaman=0", 0, 0, map[string]any{"per_halaman": "minimal 1"}},
	}
	for _, c := range cases {
		page, perPage, err := readPage(httptest.NewRequest("GET", "/"+c.query, nil))
		if c.detail == nil {
			if err != nil || page != c.page || perPage != c.perPage {
				t.Errorf("%q: got %d, %d, %v", c.query, page, perPage, err)
			}
			continue
		}
		e, ok := apperr.As(err)
		if !ok || e.Code != "VALIDASI_GAGAL" || !reflect.DeepEqual(e.Detail, c.detail) {
			t.Errorf("%q: err = %v detail = %v", c.query, err, e)
		}
	}
}
