package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/gunturdwiap/go-url-shortener/db/sqlc"
	"github.com/gunturdwiap/go-url-shortener/internal/config"
	app "github.com/gunturdwiap/go-url-shortener/internal/http"
	"github.com/gunturdwiap/go-url-shortener/internal/repository"
	"github.com/gunturdwiap/go-url-shortener/internal/service"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	conn, err := pgx.Connect(ctx, cfg.DatabaseUrl)
	if err != nil {
		return fmt.Errorf("error connecting to database: %w", err)
	}
	defer conn.Close(ctx)

	queries := sqlc.New(conn)
	urlRepo := repository.NewPostgresUrlRepository(queries)
	urlService := service.NewUrlService(urlRepo)
	urlHandler := app.NewUrlHandler(urlService)
	router := app.NewRouter(urlHandler)

	addr := ":" + cfg.Port
	fmt.Println("Listening on", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}
