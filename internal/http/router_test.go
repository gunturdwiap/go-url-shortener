package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apphttp "github.com/gunturdwiap/go-url-shortener/internal/http"
	"github.com/gunturdwiap/go-url-shortener/internal/repository"
	"github.com/gunturdwiap/go-url-shortener/internal/service"
)

type ShortenRequest struct {
	Url string `json:"url"`
}

type ShortenResponse struct {
	ID        int    `json:"id"`
	Url       string `json:"url"`
	ShortCode string `json:"shortCode"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type StatsResponse struct {
	ShortenResponse
	AccessCount int `json:"accessCount"`
}

func executeRequest(router *http.ServeMux, req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func TestEndToEndUrlShortener(t *testing.T) {
	router := NewTestRouter()

	originalUrl := "https://www.google.com/search?q=go+lang+e2e+test"
	updatedUrl := "https://www.google.com/maps/place/Goa"
	var shortCode string
	var initialResponse ShortenResponse

	t.Run("Create Short Url", func(t *testing.T) {
		reqBody := ShortenRequest{Url: originalUrl}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/shorten", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Fatalf("handler returned wrong status code for POST: got %v, want %v. Response body: %s", status, http.StatusCreated, rr.Body.String())
		}

		if err := json.NewDecoder(rr.Body).Decode(&initialResponse); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}

		if initialResponse.Url != originalUrl {
			t.Errorf("expected Url to be %s, got %s", originalUrl, initialResponse.Url)
		}

		if initialResponse.ShortCode == "" {
			t.Fatal("expected a shortCode, got empty string")
		}

		shortCode = initialResponse.ShortCode
		t.Logf("Successfully created short Url with code: %s", shortCode)
	})

	if shortCode == "" {
		t.Fatalf("Cannot proceed with E2E test as shortCode was not generated in the Create step.")
	}

	t.Run("Retrieve Short Url Details", func(t *testing.T) {
		url := fmt.Sprintf("/shorten/%s", shortCode)
		req, _ := http.NewRequest(http.MethodGet, url, nil)

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusOK {
			t.Fatalf("handler returned wrong status code for GET: got %v, want %v. Response body: %s", status, http.StatusOK, rr.Body.String())
		}

		var retrieved ShortenResponse
		if err := json.NewDecoder(rr.Body).Decode(&retrieved); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}

		if retrieved.Url != originalUrl {
			t.Errorf("expected Url to be %s, got %s", originalUrl, retrieved.Url)
		}
		if retrieved.ShortCode != shortCode {
			t.Errorf("expected ShortCode to be %s, got %s", shortCode, retrieved.ShortCode)
		}
	})

	t.Run("Perform Redirect and Increment Count", func(t *testing.T) {
		url := fmt.Sprintf("/%s", shortCode) // Note the change to just /{shortCode}
		req, _ := http.NewRequest(http.MethodGet, url, nil)

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusFound && status != http.StatusMovedPermanently {
			t.Fatalf("handler returned wrong status code for Redirect: got %v, want 301 or 302. Response body: %s", status, rr.Body.String())
		}

		location := rr.Header().Get("Location")
		if location != originalUrl {
			t.Errorf("expected Location header to be %s, got %s", originalUrl, location)
		}
	})

	t.Run("Update Short Url", func(t *testing.T) {
		// Wait a second to ensure updatedAt time is strictly later
		time.Sleep(1 * time.Second)

		reqBody := ShortenRequest{Url: updatedUrl}
		body, _ := json.Marshal(reqBody)
		url := fmt.Sprintf("/shorten/%s", shortCode)

		req, _ := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusOK {
			t.Fatalf("handler returned wrong status code for PUT: got %v, want %v. Response body: %s", status, http.StatusOK, rr.Body.String())
		}

		var updated ShortenResponse
		if err := json.NewDecoder(rr.Body).Decode(&updated); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}

		if updated.Url != updatedUrl {
			t.Errorf("expected Url to be updated to %s, got %s", updatedUrl, updated.Url)
		}

		createdTime, _ := time.Parse(time.RFC3339, initialResponse.CreatedAt)
		updatedTime, _ := time.Parse(time.RFC3339, updated.UpdatedAt)
		if !updatedTime.After(createdTime) {
			t.Errorf("expected updatedAt (%s) to be after createdAt (%s)", updated.UpdatedAt, initialResponse.CreatedAt)
		}
	})

	t.Run("Get Url Statistics", func(t *testing.T) {
		url := fmt.Sprintf("/shorten/%s/stats", shortCode)
		req, _ := http.NewRequest(http.MethodGet, url, nil)

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusOK {
			t.Fatalf("handler returned wrong status code for GET /stats: got %v, want %v. Response body: %s", status, http.StatusOK, rr.Body.String())
		}

		var stats StatsResponse
		if err := json.NewDecoder(rr.Body).Decode(&stats); err != nil {
			t.Fatalf("failed to decode stats response body: %v", err)
		}

		if stats.Url != updatedUrl {
			t.Errorf("expected stats Url to be %s, got %s", updatedUrl, stats.Url)
		}

		if stats.AccessCount != 1 {
			t.Errorf("expected access count to be exactly 1, got %d", stats.AccessCount)
		}
		t.Logf("Access count retrieved: %d", stats.AccessCount)
	})

	t.Run("Delete Short Url", func(t *testing.T) {
		url := fmt.Sprintf("/shorten/%s", shortCode)
		req, _ := http.NewRequest(http.MethodDelete, url, nil)

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Fatalf("handler returned wrong status code for DELETE: got %v, want %v. Response body: %s", status, http.StatusNoContent, rr.Body.String())
		}

		if rr.Body.String() != "" {
			t.Errorf("expected empty response body for 204 No Content, got: %s", rr.Body.String())
		}
	})

	t.Run("Verify Deletion (Not Found)", func(t *testing.T) {
		url := fmt.Sprintf("/shorten/%s", shortCode)
		req, _ := http.NewRequest(http.MethodGet, url, nil)

		rr := executeRequest(router, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Fatalf("handler returned wrong status code after deletion: got %v, want %v. Response body: %s", status, http.StatusNotFound, rr.Body.String())
		}
	})
}

func NewTestRouter() *http.ServeMux {
	urlRepo := repository.NewInMemoryUrlRepository()
	urlService := service.NewUrlService(urlRepo)
	urlHandler := apphttp.NewUrlHandler(urlService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", urlHandler.ShortenHandler)
	mux.HandleFunc("GET /shorten/{shortCode}", urlHandler.GetUrlHandler)
	mux.HandleFunc("PUT /shorten/{shortCode}", urlHandler.UpdateUrlHandler)
	mux.HandleFunc("DELETE /shorten/{shortCode}", urlHandler.DeleteUrlHandler)
	mux.HandleFunc("GET /shorten/{shortCode}/stats", urlHandler.GetUrlStatisticsHandler)
	mux.HandleFunc("GET /{shortCode}", urlHandler.RedirectUrlHandler)

	return mux
}
