package config_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/config"
)

func env(over map[string]string) func(string) string {
	m := map[string]string{
		"DATABASE_URL":          "postgres://x",
		"JWT_SECRET":            strings.Repeat("s", 32),
		"KATA_SANDI_AWAL":       "rahasia123",
		"KOORDINATOR_IDENTITAS": "koor",
	}
	for k, v := range over {
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := config.Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8111" || c.WorkHours != (clock.WorkHours{Start: 420, End: 1200}) || len(c.CORSOrigins) != 0 {
		t.Fatalf("got %+v", c)
	}
	if c.DatabaseURL != "postgres://x" || string(c.JWTSecret) != strings.Repeat("s", 32) ||
		c.InitialPassword != "rahasia123" || c.CoordinatorIdentity != "koor" {
		t.Fatalf("got %+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	short := strings.Repeat("q", 31)
	cases := []struct {
		name string
		over map[string]string
		want string
	}{
		{"short secret", map[string]string{"JWT_SECRET": short}, "JWT_SECRET"},
		{"no database", map[string]string{"DATABASE_URL": ""}, "DATABASE_URL"},
		{"short password", map[string]string{"KATA_SANDI_AWAL": "1234567"}, "KATA_SANDI_AWAL"},
		{"long password", map[string]string{"KATA_SANDI_AWAL": strings.Repeat("p", 73)}, "KATA_SANDI_AWAL"},
		{"no coordinator", map[string]string{"KOORDINATOR_IDENTITAS": ""}, "KOORDINATOR_IDENTITAS"},
		{"unaligned start", map[string]string{"JAM_KERJA_MULAI": "07:15"}, "JAM_KERJA"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := config.Load(env(c.over))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want mention of %s", err, c.want)
			}
			for _, v := range c.over {
				if v != "" && strings.Contains(err.Error(), v) {
					t.Fatalf("error leaks value: %v", err)
				}
			}
		})
	}
}

func TestLoadCORSOrigins(t *testing.T) {
	c, err := config.Load(env(map[string]string{"CORS_ALLOWED_ORIGINS": " http://a , ,http://b"}))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"http://a", "http://b"}; !reflect.DeepEqual(c.CORSOrigins, want) {
		t.Fatalf("CORSOrigins = %q, want %q", c.CORSOrigins, want)
	}
}
