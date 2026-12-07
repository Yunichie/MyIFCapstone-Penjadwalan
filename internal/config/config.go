package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
)

type Config struct {
	Port                string
	DatabaseURL         string
	InitialPassword     string
	CoordinatorIdentity string
	JWTSecret           []byte
	WorkHours           clock.WorkHours
	CORSOrigins         []string
}

// Load never puts a variable's value in its errors, since some are secrets.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	get := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}
	required := func(key string) string {
		v := getenv(key)
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
		return v
	}

	c := Config{
		Port:                get("PORT", "8111"),
		DatabaseURL:         required("DATABASE_URL"),
		InitialPassword:     required("KATA_SANDI_AWAL"),
		CoordinatorIdentity: required("KOORDINATOR_IDENTITAS"),
		JWTSecret:           []byte(required("JWT_SECRET")),
	}
	if n := len(c.JWTSecret); n > 0 && n < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 bytes"))
	}
	if n := len(c.InitialPassword); n > 0 && (n < 8 || n > 72) {
		errs = append(errs, errors.New("KATA_SANDI_AWAL must be 8-72 bytes"))
	}

	wh, err := clock.ParseWorkHours(get("JAM_KERJA_MULAI", "07:00"), get("JAM_KERJA_SELESAI", "20:00"))
	if err != nil {
		errs = append(errs, errors.New("JAM_KERJA_MULAI/JAM_KERJA_SELESAI must be HH:MM on :00 or :30, start before end"))
	}
	c.WorkHours = wh

	for _, o := range strings.Split(getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return c, nil
}
