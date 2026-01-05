package main

import (
	"log"
	"log/slog"
	"os"
	"url-shortener/internal/config"
	"url-shortener/internal/lib/logger/sl"
	"url-shortener/internal/storage/sqlite"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load("local.env"); err != nil {
		log.Fatal("failed to load .env file: ", err)
	}

	// TODO: init config" cleanenv
	cfg := config.MustLoad()

	// TODO: init logger: slog log/slog
	log := sl.NewLogger(cfg.Env)

	log.Info("starting url-shortener", slog.String("env", cfg.Env))

	// TODO: init storage sqlite3
	storage, err := sqlite.NewStorage(cfg.StoragePath)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	_ = storage

	// TODO: init router chi, "chi render"
	router := chi.NewRouter()

	router.Use(middleware.Logger)
	router.Use(middleware.RequestID)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)
	// TODO: run server
}
