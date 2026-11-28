package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jl54/go-template/internal/database"
	"github.com/jl54/go-template/internal/example"

	_ "github.com/lib/pq"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("Go Template")

	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	_, err := openDB()
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}

	exampleService := example.NewService()
	exampleHandler := example.NewHandler(exampleService)

	mux := http.NewServeMux()
	mux.HandleFunc("/example", exampleHandler.HandleExample)

	server := http.Server{
		Addr:    fmt.Sprintf(":%s", os.Getenv("APP_PORT")),
		Handler: mux,
	}

	logger.Info("listening", "addr", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		return err
	}

	return nil
}

func openDB() (*database.Queries, error) {
	dsn := os.Getenv("DB_DSN")

	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
			os.Getenv("POSTGRES_HOST"),
			os.Getenv("POSTGRES_PORT"),
			os.Getenv("POSTGRES_DB"),
			os.Getenv("POSTGRES_USER"),
			os.Getenv("POSTGRES_PASSWORD"),
		)
	}

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db := database.New(conn)

	return db, nil
}
