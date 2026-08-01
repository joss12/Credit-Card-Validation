//Package httpserver
package httpserver

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joss12/cardCheck/internal/card"
)

func NewRouter(db *pgxpool.Pool, allowedOrigins []string,) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", healthHandler)

	cardService := card.NewService(db);
	cardHandler := card.NewHandler(cardService)

	r.Route("/v1", func(r chi.Router){
		cardHandler.RegisterRoutes(r)
	})

	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"status":    "ok",
		"service":   "cardcheck-api",
		"timestamp": time.Now().UTC(),
	})
}
