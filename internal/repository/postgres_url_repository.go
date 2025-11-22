package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gunturdwiap/go-url-shortener/db/sqlc"
	"github.com/gunturdwiap/go-url-shortener/internal/model"
)

type PostgresUrlRepository struct {
	db *sqlc.Queries
}

func NewPostgresUrlRepository(db *sqlc.Queries) *PostgresUrlRepository {
	return &PostgresUrlRepository{
		db: db,
	}
}
func (r *PostgresUrlRepository) Create(ctx context.Context, url *model.URL) (*model.URL, error) {
	dbUrl, err := r.db.CreateUrl(ctx, sqlc.CreateUrlParams{
		Url:       url.Url,
		ShortCode: url.ShortCode,
	})
	
	if err != nil {
		return nil, err
	}

	createdUrl := toModelURL(dbUrl)
	return &createdUrl, nil
}

func (r *PostgresUrlRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	dbUrl, err := r.db.GetUrlByShortCode(ctx, shortCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUrlNotFound
		}
		return nil, err
	}

	url := toModelURL(dbUrl)
	return &url, nil
}

// UpdateUrl implements the general update but only sets the URL field.
// This matches your current repository method signature.
func (r *PostgresUrlRepository) UpdateUrl(ctx context.Context, shortCode string, newURL string) (*model.URL, error) {
	dbUrl, err := r.db.UpdateUrlGeneral(ctx, sqlc.UpdateUrlGeneralParams{
		ShortCode: shortCode,
		Url:       newURL,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUrlNotFound
		}
		return nil, err
	}

	url := toModelURL(dbUrl)
	return &url, nil
}

func (r *PostgresUrlRepository) IncrementAccessCount(ctx context.Context, shortCode string) (*model.URL, error) {
	dbUrl, err := r.db.IncrementAccessCount(ctx, shortCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUrlNotFound
		}
		return nil, err
	}

	url := toModelURL(dbUrl)
	return &url, nil
}

func (r *PostgresUrlRepository) Delete(ctx context.Context, shortCode string) error {
	return r.db.DeleteUrl(ctx, shortCode)
}

func toModelURL(dbURL sqlc.Url) model.URL {
	return model.URL{
		ID:          int(dbURL.ID),
		Url:         dbURL.Url,
		ShortCode:   dbURL.ShortCode,
		CreatedAt:   dbURL.CreatedAt,
		UpdatedAt:   dbURL.UpdatedAt,
		AccessCount: int(dbURL.AccessCount),
	}
}
