package repository

import (
	"context"
	"errors"

	"github.com/gunturdwiap/go-url-shortener/internal/model"
)

var ErrUrlNotFound = errors.New("url not found")
var ErrUrlAlreadyExists = errors.New("url with this short code already exists")

type UrlRepository interface {
	Create(ctx context.Context, url *model.URL) (*model.URL, error)
	FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error)
	UpdateUrl(ctx context.Context, shortCode string, url string) (*model.URL, error)
	IncrementAccessCount(ctx context.Context, shortCode string) (*model.URL, error)
	Delete(ctx context.Context, shortCode string) error
}
