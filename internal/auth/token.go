package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

const tokenTTL = 2 * time.Hour

type User struct {
	Identitas string
	Peran     string
}

type Issuer struct {
	Secret []byte
	Now    clock.Source
}

type claims struct {
	Peran string `json:"peran"`
	jwt.RegisteredClaims
}

func (i Issuer) Issue(u User) (token string, expiresAt time.Time, err error) {
	now := i.Now().Truncate(time.Second)
	expiresAt = now.Add(tokenTTL)
	c := claims{
		Peran: u.Peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.Identitas,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(i.Secret)
	return token, expiresAt, err
}

func (i Issuer) Verify(token string) (User, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return i.Secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(i.Now),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return User{}, err
	}
	if c.Subject == "" || c.Peran == "" {
		return User{}, errors.New("token is missing sub or peran")
	}
	return User{Identitas: c.Subject, Peran: c.Peran}, nil
}
