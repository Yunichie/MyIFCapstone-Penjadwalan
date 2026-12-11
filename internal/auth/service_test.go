package auth_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

const initial = "sandi-awal-uji"

func newService(t *testing.T, schema string) (*auth.Service, *sql.DB) {
	t.Helper()
	d := testdb.Open(t, schema)
	return &auth.Service{
		DB:              d,
		Issuer:          auth.Issuer{Secret: secret, Now: fixed(t0)},
		Limiter:         auth.NewLimiter(fixed(t0)),
		InitialPassword: initial,
	}, d
}

func createAccount(t *testing.T, d *sql.DB, identitas, peran, password string) {
	t.Helper()
	h, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	a := store.Akun{Identitas: identitas, Peran: peran, Nama: "Uji", Email: "uji@contoh.test", HashSandi: h}
	if _, err := store.CreateAccountIfMissing(context.Background(), d, a); err != nil {
		t.Fatal(err)
	}
}

func expectAppErr(t *testing.T, err error, status int, code string) *apperr.Error {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Status != status || e.Code != code {
		t.Fatalf("err = %v, want %d %s", err, status, code)
	}
	return e
}

func TestLogin(t *testing.T) {
	s, d := newService(t, "auth_login")
	createAccount(t, d, "D01", "dosen", initial)

	r, err := s.Login(context.Background(), " D01 ", initial, "1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	if r.Peran != "dosen" || !r.WajibGantiSandi || !r.ExpiresAt.Equal(t0.Add(2*time.Hour)) {
		t.Fatalf("result = %+v", r)
	}
	if u, err := s.Issuer.Verify(r.Token); err != nil || u.Identitas != "D01" {
		t.Fatalf("token = %+v, %v", u, err)
	}
}

func TestLoginFailuresLookAlike(t *testing.T) {
	s, d := newService(t, "auth_login_fail")
	createAccount(t, d, "D01", "dosen", initial)
	ctx := context.Background()

	_, errWrong := s.Login(ctx, "D01", "salah-123", "1.1.1.1")
	_, errUnknown := s.Login(ctx, "D99", "salah-123", "1.1.1.1")
	a := expectAppErr(t, errWrong, 401, "TIDAK_TERAUTENTIKASI")
	b := expectAppErr(t, errUnknown, 401, "TIDAK_TERAUTENTIKASI")
	if a.Message != "Identitas atau kata sandi salah" || a.Message != b.Message {
		t.Fatalf("messages differ: %q vs %q", a.Message, b.Message)
	}
}

func TestLoginEmptyFields(t *testing.T) {
	s, _ := newService(t, "auth_login_empty")
	e := expectAppErr(t, func() error { _, err := s.Login(context.Background(), "  ", "", "1.1.1.1"); return err }(), 422, "VALIDASI_GAGAL")
	if e.Detail["identitas"] == nil || e.Detail["kata_sandi"] == nil {
		t.Fatalf("detail = %v", e.Detail)
	}
}

func TestLoginBlockedAfterFiveFailures(t *testing.T) {
	s, d := newService(t, "auth_login_block")
	createAccount(t, d, "D01", "dosen", initial)
	ctx := context.Background()
	for range 5 {
		s.Login(ctx, "D01", "salah-123", "1.1.1.1")
	}

	_, err := s.Login(ctx, "D01", initial, "1.1.1.1")
	e := expectAppErr(t, err, 429, "TERLALU_BANYAK_PERMINTAAN")
	if e.Detail["retry_after"] != 900 {
		t.Fatalf("retry_after = %v, want 900", e.Detail["retry_after"])
	}
	if _, err := s.Login(ctx, "D01", initial, "2.2.2.2"); err != nil {
		t.Fatalf("other IP blocked: %v", err)
	}
}

func TestLoginSuccessResetsFailures(t *testing.T) {
	s, d := newService(t, "auth_login_reset")
	createAccount(t, d, "D01", "dosen", initial)
	ctx := context.Background()
	for range 4 {
		s.Login(ctx, "D01", "salah-123", "1.1.1.1")
	}
	if _, err := s.Login(ctx, "D01", initial, "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		s.Login(ctx, "D01", "salah-123", "1.1.1.1")
	}
	if _, err := s.Login(ctx, "D01", initial, "1.1.1.1"); err != nil {
		t.Fatalf("blocked although a success reset the count: %v", err)
	}
}

func TestChangePassword(t *testing.T) {
	s, d := newService(t, "auth_change")
	createAccount(t, d, "D01", "dosen", initial)
	ctx := context.Background()

	e := expectAppErr(t, s.ChangePassword(ctx, "D01", "salah-123", "sandi-baru-123"), 422, "VALIDASI_GAGAL")
	if e.Detail["kata_sandi_lama"] != "salah" {
		t.Fatalf("detail = %v", e.Detail)
	}
	e = expectAppErr(t, s.ChangePassword(ctx, "D01", initial, initial), 422, "VALIDASI_GAGAL")
	if e.Detail["kata_sandi_baru"] == nil {
		t.Fatalf("detail = %v", e.Detail)
	}

	if err := s.ChangePassword(ctx, "D01", initial, "sandi-baru-123"); err != nil {
		t.Fatal(err)
	}
	r, err := s.Login(ctx, "D01", "sandi-baru-123", "1.1.1.1")
	if err != nil || r.WajibGantiSandi {
		t.Fatalf("login after change = %+v, %v", r, err)
	}
}

func TestEnsureCoordinator(t *testing.T) {
	_, d := newService(t, "auth_koordinator")
	ctx := context.Background()
	if err := auth.EnsureCoordinator(ctx, d, "KOOR1", initial); err != nil {
		t.Fatal(err)
	}
	first, _ := store.GetAccount(ctx, d, "KOOR1")
	if err := auth.EnsureCoordinator(ctx, d, "KOOR1", initial); err != nil {
		t.Fatal(err)
	}
	second, _ := store.GetAccount(ctx, d, "KOOR1")
	if first != second || first.Peran != "koordinator" || !first.WajibGantiSandi || !auth.CheckPassword(first.HashSandi, initial) {
		t.Fatalf("first = %+v, second = %+v", first, second)
	}
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM akun WHERE peran = 'koordinator'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("koordinator rows = %d, %v", n, err)
	}
}
