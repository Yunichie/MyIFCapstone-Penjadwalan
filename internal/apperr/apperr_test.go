package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

func TestValidation(t *testing.T) {
	e := apperr.Validation(map[string]string{"nama": "wajib diisi"})
	if e.Status != 422 || e.Code != "VALIDASI_GAGAL" || e.Message != "Masukan tidak valid" {
		t.Fatalf("got %d %s %q", e.Status, e.Code, e.Message)
	}
	if e.Detail["nama"] != "wajib diisi" {
		t.Fatalf("Detail[nama] = %v", e.Detail["nama"])
	}
}

func TestErrorString(t *testing.T) {
	if got := apperr.NotFound("Ruang R-1 tidak ditemukan").Error(); got != "TIDAK_DITEMUKAN: Ruang R-1 tidak ditemukan" {
		t.Fatalf("Error() = %q", got)
	}
}

func TestAsWrapped(t *testing.T) {
	e, ok := apperr.As(fmt.Errorf("x: %w", apperr.NotFound("a")))
	if !ok || e.Status != 404 {
		t.Fatalf("As = %v, %v", e, ok)
	}
	if _, ok := apperr.As(errors.New("plain")); ok {
		t.Fatal("plain error must not be treated as *apperr.Error")
	}
}

func TestWithDoesNotMutateOriginal(t *testing.T) {
	e := apperr.Conflict("KETERSEDIAAN_DIPAKAI", "dipakai")
	f := e.With("jadwal_id", 12)
	if _, ok := e.Detail["jadwal_id"]; ok {
		t.Fatal("With mutated the original Detail")
	}
	if f.Detail["jadwal_id"] != 12 || f.Code != e.Code || f.Status != e.Status {
		t.Fatalf("bad copy: %+v", f)
	}

	v := apperr.Validation(map[string]string{"a": "x"})
	v.With("b", "y")
	if _, ok := v.Detail["b"]; ok {
		t.Fatal("With mutated an already-populated Detail")
	}
}

func TestConstructorsReturnFreshValues(t *testing.T) {
	a := apperr.Forbidden()
	a.Message = "changed"
	if apperr.Forbidden().Message == "changed" {
		t.Fatal("Forbidden() shares its value")
	}
}

func TestFixedCodes(t *testing.T) {
	cases := []struct {
		name    string
		e       *apperr.Error
		status  int
		code    string
		message string
	}{
		{"New", apperr.New(418, "TEKO", "aku teko"), 418, "TEKO", "aku teko"},
		{"BadRequest", apperr.BadRequest("JSON tidak valid"), 400, "PERMINTAAN_RUSAK", "JSON tidak valid"},
		{"Unauthorized", apperr.Unauthorized("Identitas atau kata sandi salah"), 401, "TIDAK_TERAUTENTIKASI", "Identitas atau kata sandi salah"},
		{"Forbidden", apperr.Forbidden(), 403, "DILARANG", "Peran Anda tidak boleh mengakses ini"},
		{"PasswordChangeRequired", apperr.PasswordChangeRequired(), 403, "GANTI_SANDI_WAJIB", "Ganti kata sandi awal terlebih dahulu"},
		{"NotFound", apperr.NotFound("x"), 404, "TIDAK_DITEMUKAN", "x"},
		{"Conflict", apperr.Conflict("RUANG_SUDAH_ADA", "y"), 409, "RUANG_SUDAH_ADA", "y"},
		{"Validation", apperr.Validation(nil), 422, "VALIDASI_GAGAL", "Masukan tidak valid"},
		{"TooManyRequests", apperr.TooManyRequests(), 429, "TERLALU_BANYAK_PERMINTAAN", "Coba lagi nanti"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.e.Status != c.status || c.e.Code != c.code || c.e.Message != c.message {
				t.Fatalf("got %d %s %q, want %d %s %q", c.e.Status, c.e.Code, c.e.Message, c.status, c.code, c.message)
			}
		})
	}
}
