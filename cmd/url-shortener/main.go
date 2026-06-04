package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"

	"github.com/eugene-pi/url-shortener/internal/httpsrv/handlers"
	"github.com/eugene-pi/url-shortener/internal/storage/sqlite"
)

// Global koanf instance. Use "." as the key path delimiter. This can be "/" or any character.
var k = koanf.New(".")

func main() {
	// Load YAML config.
	if err := k.Load(file.Provider("config/local.yaml"), yaml.Parser()); err != nil {
		slog.Error("error loading config: " + err.Error())
	}
	initLogger(k.String("env"))
	isDebug := k.String("env") == "local" || k.String("env") == "dev"
	slog.Info("Starting URL Shortener Service")

	slog.Debug("Configuration loaded", "config", k.Raw())
	chExit := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go run(&chExit, &wg, isDebug)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	slog.Debug("Service shutdown signal received")
	close(chExit)
	wg.Wait()
	slog.Info("URL Shortener Service stopped")
}

func initLogger(env string) {
	switch env {
	case "local", "dev":
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))
	case "prod":
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	default:
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))
	}
}

func run(chExit *chan struct{}, wg *sync.WaitGroup, isDebug bool) {
	defer (*wg).Done()
	s, err := sqlite.NewStorage(k.String("storage_path"))
	if err != nil {
		slog.Error("failed to initialize storage: " + err.Error())
		return
	}
	defer s.Close()

	router := chi.NewRouter()

	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(middleware.URLFormat)

	lvl := slog.LevelInfo
	if isDebug {
		lvl = slog.LevelDebug
	}
	router.Use(httplog.RequestLogger(slog.Default(), &httplog.Options{
		Level:         lvl,
		Schema:        httplog.SchemaECS,
		RecoverPanics: true,
	}))
	router.Post("/save", handlers.NewSaveHandler(slog.Default(), s))
	router.Get("/{alias}", handlers.NewRedirectHandler(slog.Default(), s))
	router.Delete("/{alias}", handlers.NewRemoveHandler(slog.Default(), s))

	srv := &http.Server{
		Addr:        k.String("http_server.address"),
		Handler:     router,
		ReadTimeout: k.Duration("http_server.timeout"),
		IdleTimeout: k.Duration("http_server.idle_timeout"),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			panic(err)
		}
	}()

	<-*chExit
	slog.Info("Shutting down URL Shortener Service")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
