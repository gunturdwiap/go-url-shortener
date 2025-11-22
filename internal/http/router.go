package http

import (
	"net/http"

	"github.com/gunturdwiap/go-url-shortener/db/sqlc"
	"github.com/gunturdwiap/go-url-shortener/internal/http/handler"
	"github.com/gunturdwiap/go-url-shortener/internal/repository"
	"github.com/gunturdwiap/go-url-shortener/internal/service"
	"github.com/jackc/pgx/v5"
)

func NewRouter(conn *pgx.Conn) *http.ServeMux {
	queries := sqlc.New(conn)
	urlRepo := repository.NewPostgresUrlRepository(queries)
	urlService := service.NewUrlService(urlRepo)
	urlHandler := handler.NewUrlHandler(urlService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", urlHandler.ShortenHandler)
	mux.HandleFunc("GET /shorten/{shortCode}", urlHandler.GetUrlHandler)
	mux.HandleFunc("PUT /shorten/{shortCode}", urlHandler.UpdateUrlHandler)
	mux.HandleFunc("DELETE /shorten/{shortCode}", urlHandler.DeleteUrlHandler)
	mux.HandleFunc("GET /shorten/{shortCode}/stats", urlHandler.GetUrlStatisticsHandler)
	mux.HandleFunc("GET /{shortCode}", urlHandler.RedirectUrllHandler)

	return mux
}
