package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"besocrates-api/internal/service"
)

var secret = []byte(strings.Repeat("k", 32))

type clock struct{ t time.Time }

func (c *clock) Now() time.Time { return c.t }

func newAuth(c *clock, pass string) *service.AuthService {
	return service.NewAuthService(service.Credentials{User: "admin", Password: pass}, secret, time.Hour,
		service.WithClock(c.Now), service.WithLimit(3, time.Minute))
}

func TestAuth_LoginGivesWorkingToken(t *testing.T) {
	s := newAuth(&clock{time.Now()}, "secret")
	tok, err := s.Login(context.Background(), "1.1.1.1", " admin ", "secret")
	if err != nil || tok == "" {
		t.Fatalf("%q %v", tok, err)
	}
	if err := s.Authorize(tok); err != nil {
		t.Fatal(err)
	}
}

func TestAuth_WrongPassword(t *testing.T) {
	_, err := newAuth(&clock{time.Now()}, "secret").Login(context.Background(), "1.1.1.1", "admin", "nope")
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatal(err)
	}
}

func TestAuth_LimitsFailuresPerIPAndWindowExpires(t *testing.T) {
	c := &clock{time.Now()}
	s := newAuth(c, "secret")
	ctx := context.Background()
	for range 3 {
		s.Login(ctx, "1.1.1.1", "admin", "nope")
	}
	if _, err := s.Login(ctx, "1.1.1.1", "admin", "secret"); !errors.Is(err, service.ErrTooManyAttempts) {
		t.Fatalf("после 3 неудач: %v", err)
	}
	if _, err := s.Login(ctx, "2.2.2.2", "admin", "secret"); err != nil {
		t.Fatalf("другой IP не должен страдать: %v", err)
	}
	c.t = c.t.Add(time.Minute)
	if _, err := s.Login(ctx, "1.1.1.1", "admin", "secret"); err != nil {
		t.Fatalf("окно прошло: %v", err)
	}
}

func TestAuth_TokenExpires(t *testing.T) {
	c := &clock{time.Now()}
	s := newAuth(c, "secret")
	tok, _ := s.Login(context.Background(), "ip", "admin", "secret")
	c.t = c.t.Add(59 * time.Minute)
	if s.Authorize(tok) != nil {
		t.Fatal("свежий токен отвергнут")
	}
	c.t = c.t.Add(2 * time.Minute)
	if !errors.Is(s.Authorize(tok), service.ErrUnauthorized) {
		t.Fatal("просроченный токен принят")
	}
}

func TestAuth_RejectsForgedTokens(t *testing.T) {
	c := &clock{time.Now()}
	s := newAuth(c, "secret")
	tok, _ := s.Login(context.Background(), "ip", "admin", "secret")
	exp, sig, _ := strings.Cut(tok, ".")
	for _, bad := range []string{"", ".", "abc", "1.x", exp + "9." + sig} {
		if s.Authorize(bad) == nil {
			t.Errorf("%q принят", bad)
		}
	}
	// смена пароля разлогинивает
	if newAuth(c, "new-pass").Authorize(tok) == nil {
		t.Fatal("токен пережил смену пароля")
	}
}
