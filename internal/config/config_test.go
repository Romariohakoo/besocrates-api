package config_test

import (
	"strings"
	"testing"
	"time"

	"besocrates-api/internal/config"
)

func setenv(t *testing.T, vars map[string]string) {
	for _, k := range []string{"ADDR", "DATA_FILE", "STATIC_DIR", "CORS_ORIGIN", "ADMIN_USER", "ADMIN_PASSWORD", "TOKEN_SECRET", "TOKEN_TTL", "TRUST_PROXY"} {
		t.Setenv(k, vars[k])
	}
}

func TestDefaults(t *testing.T) {
	setenv(t, map[string]string{"ADMIN_USER": "a", "ADMIN_PASSWORD": "b"})
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":8080" || c.DataFile != "data/quotes.json" || c.TokenTTL != 12*time.Hour || len(c.TokenSecret) < 32 || !c.RandomSecret {
		t.Fatalf("%+v", c)
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"без логина":    {"ADMIN_PASSWORD": "b"},
		"без пароля":    {"ADMIN_USER": "a"},
		"короткий ключ": {"ADMIN_USER": "a", "ADMIN_PASSWORD": "b", "TOKEN_SECRET": "short"},
		"плохой TTL":    {"ADMIN_USER": "a", "ADMIN_PASSWORD": "b", "TOKEN_TTL": "завтра"},
		"нулевой TTL":   {"ADMIN_USER": "a", "ADMIN_PASSWORD": "b", "TOKEN_TTL": "0s"},
	}
	for name, vars := range cases {
		t.Run(name, func(t *testing.T) {
			setenv(t, vars)
			if _, err := config.Load(); err == nil {
				t.Error("ждали ошибку")
			}
		})
	}
}

func TestOverrides(t *testing.T) {
	setenv(t, map[string]string{
		"ADMIN_USER": "a", "ADMIN_PASSWORD": "b", "TOKEN_SECRET": strings.Repeat("s", 32),
		"ADDR": ":9000", "TOKEN_TTL": "30m", "TRUST_PROXY": "1", "CORS_ORIGIN": "https://x.example/",
	})
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":9000" || c.TokenTTL != 30*time.Minute || !c.TrustProxy || c.CORSOrigin != "https://x.example" || c.RandomSecret {
		t.Fatalf("%+v", c)
	}
}
