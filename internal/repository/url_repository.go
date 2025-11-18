package repository

import (
	"context"

	"github.com/gunturdwiap/go-url-shortener/internal/model"
)

type UrlRepository interface {
	Create(ctx context.Context, url *model.URL) (*model.URL, error)
	FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error)
	FindAll(ctx context.Context) ([]model.URL, error)
	Update(ctx context.Context, shortCode string, updated *model.URL) (*model.URL, error)
	Delete(ctx context.Context, shortCode string) error
	Count(ctx context.Context) int
}
