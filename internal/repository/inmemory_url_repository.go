package repository

import (
	"context"
	"errors"
	"time" // Added for completeness in an update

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

func (r *InMemoryUrlRepository) FindAll(ctx context.Context) ([]model.URL, error) {
	allUrls := make([]model.URL, 0, len(r.urls))
	for _, urlPtr := range r.urls {
		allUrls = append(allUrls, *urlPtr)
	}
	return allUrls, nil
}

func (r *InMemoryUrlRepository) Update(ctx context.Context, shortCode string, updated *model.URL) (*model.URL, error) {
	existingUrl, ok := r.urls[shortCode]
	if !ok {
		return nil, ErrUrlNotFound
	}

	existingUrl.Url = updated.Url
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

func (r *InMemoryUrlRepository) Count(ctx context.Context) int {
	return len(r.urls)
}
