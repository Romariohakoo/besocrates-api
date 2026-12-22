package repository_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"besocrates-api/internal/model"
	"besocrates-api/internal/repository"
)

func TestContract(t *testing.T) {
	testContract(t, func(t *testing.T) repository.QuoteRepository {
		s, err := repository.OpenFile(filepath.Join(t.TempDir(), "q.json"), nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	})
}

func TestSeedsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "q.json")
	seed := []byte(`[{"id":3,"text":"a","author":"b"},{"id":5,"text":"c","author":"d"}]`)
	s, err := repository.OpenFile(path, seed)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := s.List(context.Background())
	if len(got) != 2 || got[1].ID != 5 || got[1].Author != "d" {
		t.Fatalf("%+v", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("файл не создан: %v", err)
	}
	q, _ := s.Create(context.Background(), model.Content{Text: "x", Author: "y"})
	if q.ID != 6 {
		t.Fatalf("следующий id после стартовых: %d", q.ID)
	}
}

func TestSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.json")
	ctx := context.Background()
	s, _ := repository.OpenFile(path, nil)
	a, _ := s.Create(ctx, model.Content{Text: "a", Author: "b"})
	b, _ := s.Create(ctx, model.Content{Text: "c", Author: "d"})
	s.Delete(ctx, b.ID)

	s2, err := repository.OpenFile(path, []byte(`[{"id":99,"text":"seed","author":"x"}]`))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := s2.List(ctx)
	if len(got) != 1 || got[0].ID != a.ID {
		t.Fatalf("seed не должен перезаписывать данные: %+v", got)
	}
	n, _ := s2.Create(ctx, model.Content{Text: "e", Author: "f"})
	if n.ID <= b.ID {
		t.Fatalf("после перезапуска id %d переиспользован", n.ID)
	}
}

func TestBlurredSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.json")
	ctx := context.Background()
	os.WriteFile(path, []byte(`{"next_id":2,"quotes":[{"id":1,"text":"старая","author":"b"}]}`), 0o644)
	s, err := repository.OpenFile(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := s.List(ctx); got[0].Blurred {
		t.Fatal("запись без поля blurred должна быть обычной")
	}
	if _, err := s.Update(ctx, 1, model.Content{Text: "старая", Author: "b", Blurred: true}); err != nil {
		t.Fatal(err)
	}
	s.Create(ctx, model.Content{Text: "новая", Author: "d", Blurred: true})

	s2, _ := repository.OpenFile(path, nil)
	got, _ := s2.List(ctx)
	if len(got) != 2 || !got[0].Blurred || !got[1].Blurred {
		t.Fatalf("метка потерялась: %+v", got)
	}
}

func TestBrokenFileIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.json")
	os.WriteFile(path, []byte("{oops"), 0o644)
	if _, err := repository.OpenFile(path, nil); err == nil {
		t.Fatal("битый файл должен давать ошибку, а не пустую базу")
	}
}

// testContract — общие проверки для любой реализации QuoteRepository. newRepo возвращает пустое хранилище.
func testContract(t *testing.T, newRepo func(t *testing.T) repository.QuoteRepository) {
	ctx := context.Background()
	c := func(text string) model.Content { return model.Content{Text: text, Author: "А"} }

	t.Run("пустое хранилище — пустой список, не nil", func(t *testing.T) {
		got, err := newRepo(t).List(ctx)
		if err != nil || got == nil || len(got) != 0 {
			t.Fatalf("%v %v", got, err)
		}
	})

	t.Run("create выдаёт растущие id и сохраняет порядок", func(t *testing.T) {
		r := newRepo(t)
		a, _ := r.Create(ctx, c("a"))
		b, _ := r.Create(ctx, c("b"))
		if b.ID <= a.ID {
			t.Fatalf("id: %d, %d", a.ID, b.ID)
		}
		got, _ := r.List(ctx)
		if len(got) != 2 || got[0].Text != "a" || got[1].Text != "b" {
			t.Fatalf("%v", got)
		}
	})

	t.Run("update меняет содержимое", func(t *testing.T) {
		r := newRepo(t)
		a, _ := r.Create(ctx, c("a"))
		u, err := r.Update(ctx, a.ID, c("новое"))
		if err != nil || u.ID != a.ID || u.Text != "новое" {
			t.Fatalf("%v %v", u, err)
		}
		got, _ := r.List(ctx)
		if got[0].Text != "новое" {
			t.Fatalf("%v", got)
		}
	})

	t.Run("update и delete несуществующей — ErrNotFound", func(t *testing.T) {
		r := newRepo(t)
		if _, err := r.Update(ctx, 404, c("x")); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("update: %v", err)
		}
		if err := r.Delete(ctx, 404); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("delete: %v", err)
		}
	})

	t.Run("удалённый id не переиспользуется", func(t *testing.T) {
		r := newRepo(t)
		r.Create(ctx, c("a"))
		b, _ := r.Create(ctx, c("b"))
		if err := r.Delete(ctx, b.ID); err != nil {
			t.Fatal(err)
		}
		n, _ := r.Create(ctx, c("c"))
		if n.ID <= b.ID {
			t.Fatalf("id %d переиспользован (был %d)", n.ID, b.ID)
		}
	})

	t.Run("list возвращает копию", func(t *testing.T) {
		r := newRepo(t)
		r.Create(ctx, c("a"))
		got, _ := r.List(ctx)
		got[0].Text = "испорчено"
		again, _ := r.List(ctx)
		if again[0].Text != "a" {
			t.Fatal("хранилище отдало внутренний срез")
		}
	})
}
