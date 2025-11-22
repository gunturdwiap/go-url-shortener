package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gunturdwiap/go-url-shortener/internal/service"
)

type ShortenUrlRequest struct {
	Url string `json:"url"`
}

type UrlHandler struct {
	service *service.UrlService
}

func NewUrlHandler(service *service.UrlService) *UrlHandler {
	return &UrlHandler{service: service}
}

func (h *UrlHandler) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	var shortenRequest ShortenUrlRequest
	if err := json.NewDecoder(r.Body).Decode(&shortenRequest); err != nil {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.CreateShortUrl(r.Context(), shortenRequest.Url)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response(w, url, http.StatusOK)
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

	response(w, url, http.StatusOK)
}

func (h *UrlHandler) UpdateUrlHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	var shortenRequest ShortenUrlRequest
	err := json.NewDecoder(r.Body).Decode(&shortenRequest)
	if shortCode == "" || err != nil {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	url, err := h.service.UpdateUrl(r.Context(), shortCode, shortenRequest.Url)
	if err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	response(w, url, http.StatusOK)
}

func (h *UrlHandler) DeleteUrlHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	if shortCode == "" {
		errorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	err := h.service.DeleteUrl(r.Context(), shortCode)
	if err != nil {
		errorResponse(w, "Url not found", http.StatusNotFound)
		return
	}

	response(w, nil, http.StatusOK)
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

	response(w, url, http.StatusOK)
}

func (h *UrlHandler) RedirectUrllHandler(w http.ResponseWriter, r *http.Request) {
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

	w.WriteHeader(http.StatusPermanentRedirect)
	http.Redirect(w, r, url.Url, http.StatusPermanentRedirect)
}

func errorResponse(w http.ResponseWriter, message string, code int) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func response(w http.ResponseWriter, body any, code int) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body)
}
