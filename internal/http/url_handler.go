package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gunturdwiap/go-url-shortener/internal/model"
	"github.com/gunturdwiap/go-url-shortener/internal/service"
)

type ShortenUrlRequest struct {
	Url string `json:"url"`
}

type UrlResponse struct {
	ID        int       `json:"id"`
	Url       string    `json:"url"`
	ShortCode string    `json:"shortCode"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UrlStatsResponse struct {
	UrlResponse
	AccessCount int `json:"accessCount"`
}

type UrlHandler struct {
	service *service.UrlService
}

func NewUrlHandler(service *service.UrlService) *UrlHandler {
	return &UrlHandler{service: service}
}

func (h *UrlHandler) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	var req ShortenUrlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.CreateShortUrl(r.Context(), req.Url)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response(w, toUrlResponse(url), http.StatusCreated)
}

func (h *UrlHandler) GetUrlHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	if shortCode == "" {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.GetUrl(r.Context(), shortCode)
	if err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	response(w, toUrlResponse(url), http.StatusOK)
}

func (h *UrlHandler) UpdateUrlHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	if shortCode == "" {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	var req ShortenUrlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.UpdateUrl(r.Context(), shortCode, req.Url)
	if err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	response(w, toUrlResponse(url), http.StatusOK)
}

func (h *UrlHandler) DeleteUrlHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	if shortCode == "" {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteUrl(r.Context(), shortCode); err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	response(w, nil, http.StatusNoContent)
}

func (h *UrlHandler) GetUrlStatisticsHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	if shortCode == "" {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.GetUrl(r.Context(), shortCode)
	if err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	response(w, UrlStatsResponse{
		UrlResponse: toUrlResponse(url),
		AccessCount: url.AccessCount,
	}, http.StatusOK)
}

func (h *UrlHandler) RedirectUrlHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	if shortCode == "" {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.GetUrlAndIncrementAccessCount(r.Context(), shortCode)
	if err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url.Url, http.StatusFound)
}

func errorResponse(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func response(w http.ResponseWriter, body any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if body == nil {
		return
	}

	json.NewEncoder(w).Encode(body)
}

func toUrlResponse(u *model.URL) UrlResponse {
	return UrlResponse{
		ID:        u.ID,
		Url:       u.Url,
		ShortCode: u.ShortCode,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
