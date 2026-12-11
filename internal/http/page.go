package http

import (
	"net/http"
	"strconv"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

type Page[T any] struct {
	Data       []T `json:"data"`
	Halaman    int `json:"halaman"`
	PerHalaman int `json:"per_halaman"`
	Total      int `json:"total"`
}

func readPage(r *http.Request) (page, perPage int, err error) {
	detail := map[string]string{}
	page = intParam(r, "halaman", 1, 1, 0, detail)
	perPage = intParam(r, "per_halaman", 20, 1, 100, detail)
	if len(detail) > 0 {
		return 0, 0, apperr.Validation(detail)
	}
	return page, perPage, nil
}

// intParam records a problem in detail instead of returning an error, so all
// bad parameters are reported together; max 0 means no upper bound.
func intParam(r *http.Request, name string, def, min, max int, detail map[string]string) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	switch {
	case err != nil:
		detail[name] = "harus bilangan bulat"
	case n < min:
		detail[name] = "minimal " + strconv.Itoa(min)
	case max > 0 && n > max:
		detail[name] = "maksimal " + strconv.Itoa(max)
	}
	return n
}
