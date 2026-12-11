package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

const wrongCredentials = "Identitas atau kata sandi salah"

// dummyHash is compared against when the account does not exist, so an
// unknown identity costs as much time as a wrong password.
var dummyHash = sync.OnceValue(func() string {
	h, _ := HashPassword("dummy-password-for-timing")
	return h
})

type Service struct {
	DB              *sql.DB
	Issuer          Issuer
	Limiter         *Limiter
	InitialPassword string
}

type LoginResult struct {
	Token           string
	ExpiresAt       time.Time
	Peran           string
	WajibGantiSandi bool
}

func (s *Service) Login(ctx context.Context, identitas, password, ip string) (LoginResult, error) {
	identitas = strings.TrimSpace(identitas)
	detail := map[string]string{}
	if identitas == "" {
		detail["identitas"] = "wajib diisi"
	}
	if password == "" {
		detail["kata_sandi"] = "wajib diisi"
	}
	if len(detail) > 0 {
		return LoginResult{}, apperr.Validation(detail)
	}

	key := identitas + "|" + ip
	if wait, ok := s.Limiter.Check(key); !ok {
		return LoginResult{}, apperr.TooManyRequests().With("retry_after", int(wait/time.Second))
	}

	a, err := store.GetAccount(ctx, s.DB, identitas)
	if errors.Is(err, sql.ErrNoRows) {
		CheckPassword(dummyHash(), password)
		s.Limiter.Fail(key)
		return LoginResult{}, apperr.Unauthorized(wrongCredentials)
	}
	if err != nil {
		return LoginResult{}, err
	}
	if !CheckPassword(a.HashSandi, password) {
		s.Limiter.Fail(key)
		return LoginResult{}, apperr.Unauthorized(wrongCredentials)
	}
	s.Limiter.Reset(key)

	token, exp, err := s.Issuer.Issue(User{Identitas: a.Identitas, Peran: a.Peran})
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: token, ExpiresAt: exp, Peran: a.Peran, WajibGantiSandi: a.WajibGantiSandi}, nil
}

func (s *Service) ChangePassword(ctx context.Context, identitas, old, new string) error {
	a, err := store.GetAccount(ctx, s.DB, identitas)
	if err != nil {
		return err
	}
	detail := ValidateNewPassword(new, old, s.InitialPassword)
	if !CheckPassword(a.HashSandi, old) {
		if detail == nil {
			detail = map[string]string{}
		}
		detail["kata_sandi_lama"] = "salah"
	}
	if detail != nil {
		return apperr.Validation(detail)
	}
	h, err := HashPassword(new)
	if err != nil {
		return err
	}
	return store.SetPassword(ctx, s.DB, identitas, h)
}

func EnsureCoordinator(ctx context.Context, db *sql.DB, identitas, initialPassword string) error {
	h, err := HashPassword(initialPassword)
	if err != nil {
		return err
	}
	_, err = store.CreateAccountIfMissing(ctx, db, store.Akun{
		Identitas: identitas,
		Peran:     "koordinator",
		Nama:      "Koordinator",
		Email:     "koordinator@contoh.test",
		HashSandi: h,
	})
	return err
}
