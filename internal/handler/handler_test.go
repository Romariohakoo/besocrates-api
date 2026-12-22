package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"besocrates-api/internal/handler"
	"besocrates-api/internal/model"
	"besocrates-api/internal/service"
)

type fakeQuotes struct {
	err     error
	lastID  model.ID
	lastTxt string
}

func (f *fakeQuotes) List(context.Context) ([]model.Quote, error) {
	return []model.Quote{{ID: 1, Content: model.Content{Text: "Делай.", Author: "Ника"}}}, f.err
}
func (f *fakeQuotes) Create(_ context.Context, text, author string, blurred bool) (model.Quote, error) {
	f.lastTxt = text
	return model.Quote{ID: 2, Content: model.Content{Text: text, Author: author, Blurred: blurred}}, f.err
}
func (f *fakeQuotes) Update(_ context.Context, id model.ID, text, author string, blurred bool) (model.Quote, error) {
	f.lastID = id
	return model.Quote{ID: id, Content: model.Content{Text: text, Author: author, Blurred: blurred}}, f.err
}
func (f *fakeQuotes) Delete(_ context.Context, id model.ID) error { f.lastID = id; return f.err }

type fakeAuth struct {
	loginErr error
	lastIP   string
}

func (f *fakeAuth) Login(_ context.Context, ip, user, pass string) (string, error) {
	f.lastIP = ip
	if f.loginErr != nil {
		return "", f.loginErr
	}
	return "tok", nil
}
func (f *fakeAuth) Authorize(tok string) error {
	if tok != "tok" {
		return service.ErrUnauthorized
	}
	return nil
}

func setup(t *testing.T, q *fakeQuotes, a *fakeAuth, opt handler.Options) http.Handler {
	t.Helper()
	if q == nil {
		q = &fakeQuotes{}
	}
	if a == nil {
		a = &fakeAuth{}
	}
	return handler.NewRouter(q, a, opt)
}

func call(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "10.0.0.1:5555"
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func errorText(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var e struct{ Error string }
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || e.Error == "" {
		t.Fatalf("ждали {error}, пришло %q", w.Body)
	}
	return e.Error
}

func TestListQuotes_JSONShape(t *testing.T) {
	w := call(setup(t, nil, nil, handler.Options{}), "GET", "/api/quotes", "", "")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `[{"id":1,"text":"Делай.","author":"Ника","blurred":false}]` {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatal(ct)
	}
}

func TestLogin(t *testing.T) {
	a := &fakeAuth{}
	w := call(setup(t, nil, a, handler.Options{}), "POST", "/api/auth/login", "", `{"username":"u","password":"p"}`)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"token":"tok"}` {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if a.lastIP != "10.0.0.1" {
		t.Fatalf("ip %q", a.lastIP)
	}
}

func TestLogin_ErrorsMapToStatus(t *testing.T) {
	cases := map[error]int{service.ErrInvalidCredentials: 401, service.ErrTooManyAttempts: 429}
	for err, code := range cases {
		w := call(setup(t, nil, &fakeAuth{loginErr: err}, handler.Options{}), "POST", "/api/auth/login", "", `{}`)
		if w.Code != code {
			t.Errorf("%v: %d", err, w.Code)
		}
		errorText(t, w)
	}
}

func TestLogin_TrustProxyTakesLastForwardedIP(t *testing.T) {
	a := &fakeAuth{}
	h := setup(t, nil, a, handler.Options{TrustProxy: true})
	r := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{}`))
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 1.2.3.4")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if a.lastIP != "1.2.3.4" {
		t.Fatalf("ip %q", a.lastIP)
	}
}

func TestWritesNeedToken(t *testing.T) {
	h := setup(t, nil, nil, handler.Options{})
	for _, c := range [][2]string{{"POST", "/api/quotes"}, {"PUT", "/api/quotes/1"}, {"DELETE", "/api/quotes/1"}} {
		for _, tok := range []string{"", "wrong"} {
			w := call(h, c[0], c[1], tok, `{"text":"a","author":"b"}`)
			if w.Code != 401 {
				t.Errorf("%s %s токен %q: %d", c[0], c[1], tok, w.Code)
			}
		}
	}
}

func TestCreate(t *testing.T) {
	q := &fakeQuotes{}
	w := call(setup(t, q, nil, handler.Options{}), "POST", "/api/quotes", "tok", `{"text":"Новая","author":"Я","blurred":true}`)
	if w.Code != 201 || !strings.Contains(w.Body.String(), `"id":2`) || !strings.Contains(w.Body.String(), `"blurred":true`) || q.lastTxt != "Новая" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestUpdateAndDelete_PassID(t *testing.T) {
	q := &fakeQuotes{}
	h := setup(t, q, nil, handler.Options{})
	if w := call(h, "PUT", "/api/quotes/42", "tok", `{"text":"a","author":"b"}`); w.Code != 200 || q.lastID != 42 {
		t.Fatalf("put: %d id %d", w.Code, q.lastID)
	}
	if w := call(h, "DELETE", "/api/quotes/43", "tok", ""); w.Code != 204 || w.Body.Len() != 0 || q.lastID != 43 {
		t.Fatalf("delete: %d id %d", w.Code, q.lastID)
	}
}

func TestDomainErrorsMapToStatus(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{&model.ValidationError{Field: "text", Msg: "Нужен текст цитаты"}, 422},
		{model.ErrNotFound, 404},
		{errors.New("disk full"), 500},
	}
	for _, c := range cases {
		w := call(setup(t, &fakeQuotes{err: c.err}, nil, handler.Options{}), "PUT", "/api/quotes/1", "tok", `{"text":"a","author":"b"}`)
		if w.Code != c.code {
			t.Errorf("%v: %d", c.err, w.Code)
		}
		msg := errorText(t, w)
		if c.code == 422 && msg != "Нужен текст цитаты" {
			t.Errorf("текст валидации должен дойти до человека как есть: %q", msg)
		}
		if c.code == 500 && strings.Contains(msg, "disk") {
			t.Errorf("внутренности не должны утекать: %q", msg)
		}
	}
}

func TestBadInput(t *testing.T) {
	h := setup(t, nil, nil, handler.Options{})
	if w := call(h, "POST", "/api/quotes", "tok", `{oops`); w.Code != 400 {
		t.Errorf("битый JSON: %d", w.Code)
	}
	if w := call(h, "PUT", "/api/quotes/abc", "tok", `{}`); w.Code != 404 {
		t.Errorf("нечисловой id: %d", w.Code)
	}
	if w := call(h, "POST", "/api/quotes", "tok", `{"text":"`+strings.Repeat("a", 100<<10)+`"}`); w.Code != 400 && w.Code != 413 {
		t.Errorf("огромное тело: %d", w.Code)
	}
	if w := call(h, "GET", "/api/nope", "", ""); w.Code != 404 {
		t.Errorf("неизвестный путь: %d", w.Code)
	} else {
		errorText(t, w)
	}
}

func TestCORS(t *testing.T) {
	h := setup(t, nil, nil, handler.Options{CORSOrigin: "https://front.example"})
	r := httptest.NewRequest("OPTIONS", "/api/quotes", nil)
	r.Header.Set("Origin", "https://front.example")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "https://front.example" ||
		!strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Fatalf("preflight: %d %v", w.Code, w.Header())
	}
	r = httptest.NewRequest("GET", "/api/quotes", nil)
	r.Header.Set("Origin", "https://evil.example")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("чужой домен получил CORS")
	}
}

func TestStaticSPAFallback(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html>app"), 0o644)
	os.WriteFile(filepath.Join(dir, "assets", "app-abc.js"), []byte("js"), 0o644)
	os.WriteFile(filepath.Join(dir, "favicon.svg"), []byte("<svg/>"), 0o644)
	h := setup(t, nil, nil, handler.Options{StaticDir: dir})

	cases := []struct {
		path, has, cache string
		code             int
	}{
		{"/", "app", "no-cache", 200},
		{"/otvechay-na-soobshcheniya-srazu", "app", "no-cache", 200},
		{"/quote/5", "app", "no-cache", 200},
		{"/favicon.svg", "svg", "", 200},
		{"/assets/app-abc.js", "js", "immutable", 200},
		{"/assets/missing.js", "", "", 404},
		{"/etc/passwd", "app", "", 200}, // только из dist/, не с диска
	}
	for _, c := range cases {
		w := call(h, "GET", c.path, "", "")
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.has) || !strings.Contains(w.Header().Get("Cache-Control"), c.cache) {
			t.Errorf("%s: %d %q cache=%q", c.path, w.Code, w.Body, w.Header().Get("Cache-Control"))
		}
	}
}
