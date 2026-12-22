package service

import (
	"context"

	"besocrates-api/internal/model"
	"besocrates-api/internal/repository"
)

// QuoteService проверяет ввод и передаёт его в хранилище
type QuoteService struct {
	repo repository.QuoteRepository
}

func NewQuoteService(repo repository.QuoteRepository) *QuoteService {
	return &QuoteService{repo: repo}
}

func (s *QuoteService) List(ctx context.Context) ([]model.Quote, error) { return s.repo.List(ctx) }

func (s *QuoteService) Create(ctx context.Context, text, author string, blurred bool) (model.Quote, error) {
	c, err := model.NewContent(text, author, blurred)
	if err != nil {
		return model.Quote{}, err
	}
	return s.repo.Create(ctx, c)
}

func (s *QuoteService) Update(ctx context.Context, id model.ID, text, author string, blurred bool) (model.Quote, error) {
	c, err := model.NewContent(text, author, blurred)
	if err != nil {
		return model.Quote{}, err
	}
	return s.repo.Update(ctx, id, c)
}

func (s *QuoteService) Delete(ctx context.Context, id model.ID) error { return s.repo.Delete(ctx, id) }
