package repository

import (
	"context"
	"errors"
	"time"

	"github.com/gunturdwiap/go-url-shortener/internal/model"
)

var ErrUrlNotFound = errors.New("url not found")
var ErrUrlAlreadyExists = errors.New("url with this short code already exists")

type InMemoryUrlRepository struct {
	urls      map[string]*model.URL
	currentID int
}

func NewInMemoryUrlRepository() *InMemoryUrlRepository {
	return &InMemoryUrlRepository{
		urls:      make(map[string]*model.URL),
		currentID: 1,
	}
}

func (r *InMemoryUrlRepository) Create(ctx context.Context, url *model.URL) (*model.URL, error) {
	if _, ok := r.urls[url.ShortCode]; ok {
		return nil, ErrUrlAlreadyExists
	}

	url.ID = r.currentID
	r.currentID++
	url.CreatedAt = time.Now()

	r.urls[url.ShortCode] = url
	return url, nil
}

func (r *InMemoryUrlRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	url, ok := r.urls[shortCode]
	if !ok {
		return nil, ErrUrlNotFound
	}
	return url, nil
}

func (r *InMemoryUrlRepository) UpdateUrl(ctx context.Context, shortCode string, newURL string) (*model.URL, error) {
	existingUrl, ok := r.urls[shortCode]
	if !ok {
		return nil, ErrUrlNotFound
	}

	existingUrl.Url = newURL
	existingUrl.UpdatedAt = time.Now()

	return existingUrl, nil
}

func (r *InMemoryUrlRepository) IncrementAccessCount(ctx context.Context, shortCode string) (*model.URL, error) {
	existingUrl, ok := r.urls[shortCode]
	if !ok {
		return nil, ErrUrlNotFound
	}

	existingUrl.AccessCount++
	existingUrl.UpdatedAt = time.Now()

	return existingUrl, nil
}

func (r *InMemoryUrlRepository) Delete(ctx context.Context, shortCode string) error {
	if _, ok := r.urls[shortCode]; !ok {
		return ErrUrlNotFound
	}

	delete(r.urls, shortCode)
	return nil
}
