package http

import (
	"net/http"
)

func NewRouter(h *UrlHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", h.ShortenHandler)
	mux.HandleFunc("GET /shorten/{shortCode}", h.GetUrlHandler)
	mux.HandleFunc("PUT /shorten/{shortCode}", h.UpdateUrlHandler)
	mux.HandleFunc("DELETE /shorten/{shortCode}", h.DeleteUrlHandler)
	mux.HandleFunc("GET /shorten/{shortCode}/stats", h.GetUrlStatisticsHandler)
	mux.HandleFunc("GET /{shortCode}", h.RedirectUrlHandler)

	return mux
}
