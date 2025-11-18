package main

import (
	"net/http"

	"github.com/gunturdwiap/go-url-shortener/internal/handler"
	"github.com/gunturdwiap/go-url-shortener/internal/repository"
	"github.com/gunturdwiap/go-url-shortener/internal/service"
)

func main() {
	urlRepo := repository.NewInMemoryUrlRepository()
	urlService := service.NewUrlService(urlRepo)
	urlHandler := handler.NewUrlHandler(urlService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", urlHandler.ShortenHandler)
	mux.HandleFunc("GET /shorten/{shortCode}", urlHandler.GetUrlHandler)
	mux.HandleFunc("PUT /shorten/{shortCode}", urlHandler.UpdateUrlHandler)
	mux.HandleFunc("DELETE /shorten/{shortCode}", urlHandler.DeleteUrlHandler)
	mux.HandleFunc("GET /shorten/{shortCode}/stats", urlHandler.GetUrlStatisticsHandler)
	mux.HandleFunc("GET /{shortCode}", urlHandler.RedirectUrllHandler)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	server.ListenAndServe()
}
