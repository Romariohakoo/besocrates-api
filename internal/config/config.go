package config

import (
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	Addr         string
	DataFile     string
	StaticDir    string
	CORSOrigin   string
	AdminUser    string
	AdminPass    string
	TokenSecret  []byte
	RandomSecret bool // TOKEN_SECRET не задан
	TokenTTL     time.Duration
	TrustProxy   bool
}

// Load читает настройки из переменных окружения.
func Load() (Config, error) {
	ttl, err := time.ParseDuration(envOr("TOKEN_TTL", "12h"))
	if err != nil || ttl <= 0 {
		return Config{}, errors.New("TOKEN_TTL: нужна длительность вида 12h или 30m")
	}

	c := Config{
		Addr:        envOr("ADDR", ":8080"),
		DataFile:    envOr("DATA_FILE", "data/quotes.json"),
		StaticDir:   os.Getenv("STATIC_DIR"),
		CORSOrigin:  strings.TrimRight(os.Getenv("CORS_ORIGIN"), "/"),
		AdminUser:   os.Getenv("ADMIN_USER"),
		AdminPass:   os.Getenv("ADMIN_PASSWORD"),
		TokenSecret: []byte(os.Getenv("TOKEN_SECRET")),
		TokenTTL:    ttl,
		TrustProxy:  os.Getenv("TRUST_PROXY") == "1",
	}

	if c.AdminUser == "" || c.AdminPass == "" {
		return Config{}, errors.New("задайте ADMIN_USER и ADMIN_PASSWORD")
	}
	if err := c.ensureSecret(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// ensureSecret проверяет TOKEN_SECRET, а если он не задан — берёт случайный.
func (c *Config) ensureSecret() error {
	if len(c.TokenSecret) == 0 {
		c.TokenSecret = make([]byte, 32)
		rand.Read(c.TokenSecret)
		c.RandomSecret = true
		return nil
	}
	if len(c.TokenSecret) < 32 {
		return errors.New("TOKEN_SECRET короче 32 символов; сгенерируйте: openssl rand -base64 48")
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
