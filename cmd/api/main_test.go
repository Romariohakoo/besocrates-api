package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"besocrates-api/internal/config"
)

// Сквозной сценарий админки на всех слоях через http
func TestAdminFlow(t *testing.T) {
	cfg := config.Config{
		DataFile: filepath.Join(t.TempDir(), "q.json"), AdminUser: "admin", AdminPass: "secret",
		TokenSecret: []byte(strings.Repeat("k", 32)), TokenTTL: time.Hour,
	}
	h, err := newHandler(cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()

	req := func(method, path, token, body string) (*http.Response, []byte) {
		r, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, b
	}

	res, body := req("GET", "/api/quotes", "", "")
	var list []map[string]any
	json.Unmarshal(body, &list)
	if res.StatusCode != 200 || len(list) != 19 {
		t.Fatalf("стартовые цитаты: %d, %d шт.", res.StatusCode, len(list))
	}

	res, body = req("POST", "/api/auth/login", "", `{"username":"admin","password":"secret"}`)
	var login struct{ Token string }
	json.Unmarshal(body, &login)
	if res.StatusCode != 200 || login.Token == "" {
		t.Fatalf("вход: %d %s", res.StatusCode, body)
	}

	if res, body = req("POST", "/api/quotes", login.Token, `{"text":" ","author":"Я"}`); res.StatusCode != 422 || !strings.Contains(string(body), "Нужен текст") {
		t.Fatalf("валидация: %d %s", res.StatusCode, body)
	}
	if res, body = req("POST", "/api/quotes", login.Token, `{"text":"Новая","author":"Я"}`); res.StatusCode != 201 || !strings.Contains(string(body), `"id":20`) {
		t.Fatalf("создание: %d %s", res.StatusCode, body)
	}
	if res, _ = req("PUT", "/api/quotes/20", login.Token, `{"text":"Правка","author":"Я"}`); res.StatusCode != 200 {
		t.Fatalf("правка: %d", res.StatusCode)
	}
	if res, _ = req("DELETE", "/api/quotes/20", login.Token, ""); res.StatusCode != 204 {
		t.Fatalf("удаление: %d", res.StatusCode)
	}
	if res, _ = req("DELETE", "/api/quotes/20", "forged.token", ""); res.StatusCode != 401 {
		t.Fatalf("чужой токен: %d", res.StatusCode)
	}
}
