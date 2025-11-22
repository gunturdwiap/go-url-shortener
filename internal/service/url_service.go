package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/gunturdwiap/go-url-shortener/internal/model"
	"github.com/gunturdwiap/go-url-shortener/internal/repository"
)

type UrlService struct {
	repo repository.UrlRepository
}

func NewUrlService(repo repository.UrlRepository) *UrlService {
	return &UrlService{repo: repo}
}

func (s *UrlService) CreateShortUrl(ctx context.Context, longUrl string) (*model.URL, error) {
	shortCode, err := s.GenerateUniqueShortCode(ctx)
	if err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, &model.URL{
		Url:       longUrl,
		ShortCode: shortCode,
	})
}

func (s *UrlService) GetUrl(ctx context.Context, shortCode string) (*model.URL, error) {
	return s.repo.FindByShortCode(ctx, shortCode)
}

func (s *UrlService) UpdateUrl(ctx context.Context, shortCode string, longUrl string) (*model.URL, error) {
	return s.repo.UpdateUrl(ctx, shortCode, longUrl)

}

func (s *UrlService) DeleteUrl(ctx context.Context, shortCode string) error {
	return s.repo.Delete(ctx, shortCode)
}

func (s *UrlService) GetUrlAndIncrementAccessCount(ctx context.Context, shortCode string) (*model.URL, error) {
	return s.repo.IncrementAccessCount(ctx, shortCode)
}

const base62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const shortCodeLength = 8
const maxRetries = 10

func (s *UrlService) GenerateUniqueShortCode(ctx context.Context) (string, error) {
	for attempt := range maxRetries {
		code, err := randomBase62String(shortCodeLength)
		if err != nil {
			return "", fmt.Errorf("failed to generate random short code: %w", err)
		}

		url, _ := s.repo.FindByShortCode(ctx, code)

		if url == nil {
			return code, nil
		}

		fmt.Printf("Retrying... (Attempt %d/%d)\n", attempt+1, maxRetries)
	}

	return "", fmt.Errorf("failed to generate unique short code after %d attempts", maxRetries)
}

func randomBase62String(length int) (string, error) {
	var result strings.Builder
	base := big.NewInt(int64(len(base62)))

	for i := 0; i < length; i++ {
		randomIndex, err := rand.Int(rand.Reader, base)
		if err != nil {
			return "", fmt.Errorf("failed to generate random index: %w", err)
		}
		result.WriteByte(base62[randomIndex.Int64()])
	}

	return result.String(), nil
}
