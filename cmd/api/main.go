package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joss12/cardCheck/internal/config"
	"github.com/joss12/cardCheck/internal/database"
	"github.com/joss12/cardCheck/internal/httpserver"
	"github.com/joss12/cardCheck/internal/seed"
)

func main() {
	cfg := config.Load()

	appCtx := context.Background()

	db, err := database.Connect(appCtx, cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	if err := seed.SeedBINProfiles(appCtx, db.Pool); err != nil {
		log.Fatalf("failed to seed BIN profiles: %v", err)
	}

	router := httpserver.NewRouter(db.Pool, cfg.AllowedOrigins)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf(
			"cardCheck API running %s mode on ports %s",
			cfg.AppEnv,
			cfg.Port,
		)
		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignals := make(chan os.Signal, 1)

	signal.Notify(shutdownSignals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	case signalReceived := <-shutdownSignals:
		log.Printf("shutdown signal received: %s", signalReceived)

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)

			if closeErr := server.Close(); closeErr != nil {
				log.Printf("forced server close failed: %v", closeErr)
			}
		}
	}

	log.Println("cardCheck API stopped")
}
