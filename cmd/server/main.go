package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"readinglist/internal/books"
	"readinglist/internal/db"
	"readinglist/internal/home"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		slog.Error("failed to run server", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	store, err := db.New(ctx, "readinglist.sqlite")
	if err != nil {
		return err
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // Default for direct runs
	}

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	home.Serve(mux)
	books.Serve(store, mux)

	slog.Info("🚀 Starting server", slog.String("port", port))
	return http.ListenAndServe(fmt.Sprintf(":%s", port), mux)
}
