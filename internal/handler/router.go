package handler

import (
	"context"
	"net/http"

	"besocrates-api/internal/model"
)

// QuoteService то, что HTTP-слою нужно от сервиса цитат (service.QuoteService).
type QuoteService interface {
	List(ctx context.Context) ([]model.Quote, error)
	Create(ctx context.Context, text, author string, blurred bool) (model.Quote, error)
	Update(ctx context.Context, id model.ID, text, author string, blurred bool) (model.Quote, error)
	Delete(ctx context.Context, id model.ID) error
}

// AuthService вход и проверка токена (service.AuthService).
type AuthService interface {
	Login(ctx context.Context, ip, user, password string) (string, error)
	Authorize(token string) error
}

type Options struct {
	StaticDir  string // dist/ фронта
	CORSOrigin string // домен фронта, если он не совпадает с доменом API
	TrustProxy bool   // брать IP клиента из X-Forwarded-For
}

func NewRouter(quotes QuoteService, auth AuthService, opt Options) http.Handler {
	q := &quoteHandlers{svc: quotes}
	a := &authHandlers{svc: auth, trustProxy: opt.TrustProxy}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/quotes", q.list)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.Handle("POST /api/quotes", a.require(q.create))
	mux.Handle("PUT /api/quotes/{id}", a.require(q.update))
	mux.Handle("DELETE /api/quotes/{id}", a.require(q.delete))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "Нет такого адреса")
	})
	if opt.StaticDir != "" {
		mux.Handle("/", spa(opt.StaticDir))
	}

	return cors(opt.CORSOrigin, logRequests(mux))
}
