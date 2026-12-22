package service_test

import (
	"context"
	"errors"
	"testing"

	"besocrates-api/internal/model"
	"besocrates-api/internal/service"
)

// fakeRepo запоминает, что до него дошло.
type fakeRepo struct {
	created []model.Content
	updated map[model.ID]model.Content
	deleted []model.ID
	err     error
}

func (f *fakeRepo) List(context.Context) ([]model.Quote, error) {
	return []model.Quote{{ID: 1, Content: model.Content{Text: "a", Author: "b"}}}, f.err
}
func (f *fakeRepo) Create(_ context.Context, c model.Content) (model.Quote, error) {
	f.created = append(f.created, c)
	return model.Quote{ID: 7, Content: c}, f.err
}
func (f *fakeRepo) Update(_ context.Context, id model.ID, c model.Content) (model.Quote, error) {
	if f.updated == nil {
		f.updated = map[model.ID]model.Content{}
	}
	f.updated[id] = c
	return model.Quote{ID: id, Content: c}, f.err
}
func (f *fakeRepo) Delete(_ context.Context, id model.ID) error {
	f.deleted = append(f.deleted, id)
	return f.err
}

func TestQuotes_Create_NormalizesBeforeSaving(t *testing.T) {
	repo := &fakeRepo{}
	q, err := service.NewQuoteService(repo).Create(context.Background(), " Текст ", " Автор ", true)
	if err != nil {
		t.Fatal(err)
	}
	if q.ID != 7 || repo.created[0] != (model.Content{Text: "Текст", Author: "Автор", Blurred: true}) {
		t.Fatalf("got %+v, repo %+v", q, repo.created)
	}
}

func TestQuotes_Create_InvalidNeverReachesRepo(t *testing.T) {
	repo := &fakeRepo{}
	_, err := service.NewQuoteService(repo).Create(context.Background(), "", "Автор", false)
	var ve *model.ValidationError
	if !errors.As(err, &ve) || len(repo.created) != 0 {
		t.Fatalf("err %v, created %v", err, repo.created)
	}
}

func TestQuotes_Update_InvalidNeverReachesRepo(t *testing.T) {
	repo := &fakeRepo{}
	_, err := service.NewQuoteService(repo).Update(context.Background(), 3, "Текст", "", false)
	var ve *model.ValidationError
	if !errors.As(err, &ve) || len(repo.updated) != 0 {
		t.Fatalf("err %v, updated %v", err, repo.updated)
	}
}

func TestQuotes_UpdateAndDelete_PassThroughNotFound(t *testing.T) {
	repo := &fakeRepo{err: model.ErrNotFound}
	s := service.NewQuoteService(repo)
	if _, err := s.Update(context.Background(), 3, "Текст", "Автор", false); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("update: %v", err)
	}
	if err := s.Delete(context.Background(), 3); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("delete: %v", err)
	}
}

func TestQuotes_List(t *testing.T) {
	got, err := service.NewQuoteService(&fakeRepo{}).List(context.Background())
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v %v", got, err)
	}
}
