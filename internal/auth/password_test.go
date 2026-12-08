package auth_test

import (
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
)

func TestHashPassword(t *testing.T) {
	h, err := auth.HashPassword("sandi-uji-123")
	if err != nil {
		t.Fatal(err)
	}
	if h == "sandi-uji-123" || !auth.CheckPassword(h, "sandi-uji-123") {
		t.Fatalf("hash %q does not verify", h)
	}
	if auth.CheckPassword(h, "sandi-lain-123") || auth.CheckPassword("bukan-hash", "sandi-uji-123") {
		t.Fatal("wrong password or malformed hash must not match")
	}
}

func TestValidateNewPassword(t *testing.T) {
	const old, initial = "sandi-lama-123", "sandi-awal-123"
	cases := []struct {
		name, password, want string
	}{
		{"too short", "1234567", "minimal 8 karakter"},
		{"too long", strings.Repeat("a", 73), "maksimal 72 byte"},
		{"same as old", old, "tidak boleh sama dengan kata sandi lama atau kata sandi awal"},
		{"same as initial", initial, "tidak boleh sama dengan kata sandi lama atau kata sandi awal"},
		{"ok", "sandi-baru-123", ""},
		{"ok at 72 bytes", strings.Repeat("a", 72), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := auth.ValidateNewPassword(c.password, old, initial)
			if c.want == "" {
				if got != nil {
					t.Fatalf("got %v, want nil", got)
				}
				return
			}
			if got["kata_sandi_baru"] != c.want || len(got) != 1 {
				t.Fatalf("got %v, want kata_sandi_baru=%q", got, c.want)
			}
		})
	}
}
