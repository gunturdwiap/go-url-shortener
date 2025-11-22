package repository

import (
	"context"

	"github.com/gunturdwiap/go-url-shortener/internal/model"
)

type UrlRepository interface {
	Create(ctx context.Context, url *model.URL) (*model.URL, error)
	FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error)
	UpdateUrl(ctx context.Context, shortCode string, url string) (*model.URL, error)
	IncrementAccessCount(ctx context.Context, shortCode string) (*model.URL, error)
	Delete(ctx context.Context, shortCode string) error
}
