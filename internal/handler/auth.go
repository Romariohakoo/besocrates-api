package handler

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"besocrates-api/internal/service"
)

type authHandlers struct {
	svc        AuthService
	trustProxy bool
}

func (h *authHandlers) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	tok, err := h.svc.Login(r.Context(), h.clientIP(r), in.Username, in.Password)
	switch {
	case errors.Is(err, service.ErrTooManyAttempts):
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "Слишком много попыток, подождите минуту")
	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "Неверный логин или пароль")
	case err != nil:
		writeDomainError(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]string{"token": tok})
	}
}

// require пускает дальше только с действующим токеном
func (h *authHandlers) require(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if h.svc.Authorize(strings.TrimSpace(tok)) != nil {
			writeError(w, http.StatusUnauthorized, "Нужно войти заново")
			return
		}
		next(w, r)
	})
}

func (h *authHandlers) clientIP(r *http.Request) string {
	if h.trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
