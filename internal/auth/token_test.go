package auth_test

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

var (
	secret = []byte(strings.Repeat("k", 32))
	t0     = time.Date(2026, 12, 7, 10, 0, 0, 0, clock.WIB)
)

func fixed(t time.Time) clock.Source { return func() time.Time { return t } }

func TestTokenRoundTrip(t *testing.T) {
	iss := auth.Issuer{Secret: secret, Now: fixed(t0)}
	u := auth.User{Identitas: "D01", Peran: "dosen"}
	tok, exp, err := iss.Issue(u)
	if err != nil {
		t.Fatal(err)
	}
	if !exp.Equal(t0.Add(2 * time.Hour)) {
		t.Fatalf("expiry = %v", exp)
	}
	got, err := iss.Verify(tok)
	if err != nil || got != u {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
}

func TestTokenExpired(t *testing.T) {
	tok, _, _ := auth.Issuer{Secret: secret, Now: fixed(t0)}.Issue(auth.User{Identitas: "D01", Peran: "dosen"})
	later := auth.Issuer{Secret: secret, Now: fixed(t0.Add(2*time.Hour + time.Second))}
	if _, err := later.Verify(tok); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestTokenOtherSecret(t *testing.T) {
	tok, _, _ := auth.Issuer{Secret: secret, Now: fixed(t0)}.Issue(auth.User{Identitas: "D01", Peran: "dosen"})
	other := auth.Issuer{Secret: []byte(strings.Repeat("x", 32)), Now: fixed(t0)}
	if _, err := other.Verify(tok); err == nil {
		t.Fatal("token signed with another secret accepted")
	}
}

func TestTokenAlgNone(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	exp := t0.Add(time.Hour).Unix()
	tok := enc([]byte(`{"alg":"none","typ":"JWT"}`)) + "." +
		enc([]byte(`{"sub":"KOOR1","peran":"koordinator","exp":`+strconv.FormatInt(exp, 10)+`}`)) + "."
	if _, err := (auth.Issuer{Secret: secret, Now: fixed(t0)}).Verify(tok); err == nil {
		t.Fatal("alg none accepted")
	}
}

func TestTokenMissingClaims(t *testing.T) {
	iss := auth.Issuer{Secret: secret, Now: fixed(t0)}
	tok, _, _ := iss.Issue(auth.User{Identitas: "", Peran: "dosen"})
	if _, err := iss.Verify(tok); err == nil {
		t.Fatal("token without sub accepted")
	}
}
