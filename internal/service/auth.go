package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many attempts")
	ErrUnauthorized       = errors.New("unauthorized")
)

type Credentials struct {
	User     string
	Password string
}

// AuthService вход по логину и паролю и проверка токена
type AuthService struct {
	creds   Credentials
	key     []byte
	ttl     time.Duration
	now     func() time.Time
	limiter *limiter
}

type AuthOption func(*AuthService)

func WithClock(now func() time.Time) AuthOption { return func(s *AuthService) { s.now = now } }

// WithLimit не больше max неудачных входов с одного IP за window
func WithLimit(max int, window time.Duration) AuthOption {
	return func(s *AuthService) { s.limiter = newLimiter(max, window) }
}

func NewAuthService(creds Credentials, secret []byte, ttl time.Duration, opts ...AuthOption) *AuthService {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(creds.User + "\x00" + creds.Password))
	s := &AuthService{creds: creds, key: m.Sum(nil), ttl: ttl, now: time.Now, limiter: newLimiter(5, time.Minute)}
	for _, o := range opts {
		o(s)
	}
	return s
}

func (s *AuthService) Login(_ context.Context, ip, user, password string) (string, error) {
	now := s.now()
	if s.limiter.blocked(ip, now) {
		return "", ErrTooManyAttempts
	}
	if !s.matches(strings.TrimSpace(user), password) {
		s.limiter.fail(ip, now)
		return "", ErrInvalidCredentials
	}
	return s.issue(now), nil
}

func (s *AuthService) Authorize(token string) error {
	if !s.valid(token, s.now()) {
		return ErrUnauthorized
	}
	return nil
}

// matches сравнивает за постоянное время, чтобы по задержке нельзя было подбирать посимвольно
func (s *AuthService) matches(user, password string) bool {
	h := func(v string) []byte { b := sha256.Sum256([]byte(v)); return b[:] }
	u := subtle.ConstantTimeCompare(h(user), h(s.creds.User))
	p := subtle.ConstantTimeCompare(h(password), h(s.creds.Password))
	return u&p == 1
}

func (s *AuthService) issue(now time.Time) string {
	exp := strconv.FormatInt(now.Add(s.ttl).Unix(), 10)
	return exp + "." + s.sign(exp)
}

func (s *AuthService) valid(token string, now time.Time) bool {
	exp, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(exp))) {
		return false
	}
	t, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && now.Unix() < t
}

func (s *AuthService) sign(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte("bs-token:" + payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
