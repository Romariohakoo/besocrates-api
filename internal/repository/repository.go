package repository

import (
	"context"

	"besocrates-api/internal/model"
)

type QuoteRepository interface {
	List(ctx context.Context) ([]model.Quote, error)
	Create(ctx context.Context, c model.Content) (model.Quote, error)
	Update(ctx context.Context, id model.ID, c model.Content) (model.Quote, error)
	Delete(ctx context.Context, id model.ID) error
}
