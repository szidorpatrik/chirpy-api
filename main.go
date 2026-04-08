package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/szidorpatrik/go-server/internal/api"
	"github.com/szidorpatrik/go-server/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	addr := os.Getenv("LISTEN_ADDR")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("PLATFORM environment variable is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	polkaKey := os.Getenv("POLKA_KEY")
	if polkaKey == "" {
		log.Fatal("POLKA_KEY environment variable is required")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)
	cfg := &api.ApiConfig{
		DbQueries: dbQueries,
		Platform:  platform,
		JwtSecret: jwtSecret,
		PolkaKey:  polkaKey,
	}
	mux := http.NewServeMux()

	// Static file server
	//fileServerHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	//mux.Handle("/app/", cfg.MiddlewareMetricsInt(fileServerHandler))

	// Admin endpoints
	mux.HandleFunc("GET /admin/metrics", cfg.MetricsHandler)
	mux.HandleFunc("POST /admin/reset", cfg.ResetMetricsHandler)

	// API endpoints
	mux.HandleFunc("GET /api/healthz", cfg.HealthzHandler)

	// Auth endpoints
	mux.HandleFunc("POST /api/login", cfg.LoginHandler)
	mux.HandleFunc("POST /api/refresh", cfg.RefreshTokenHandler)
	mux.HandleFunc("POST /api/revoke", cfg.RevokeRefreshTokenHandler)
	mux.HandleFunc("PUT /api/users", cfg.UpdateUserHandler)

	// User endpoints
	mux.HandleFunc("GET /api/users", cfg.GetUsersHandler)
	mux.HandleFunc("POST /api/users", cfg.CreateUserHandler)

	// Chirp endpoints
	mux.HandleFunc("GET /api/chirps", cfg.GetChirpsHandler)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.GetChirpByIdHandler)
	mux.HandleFunc("POST /api/chirps", cfg.CreateChirpsHandler)
	mux.HandleFunc("POST /api/validate_chirp", cfg.ValidateChirpHandler)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.DeleteChirpHandler)

	// Webhook endpoints
	mux.HandleFunc("POST /api/polka/webhooks", cfg.UpdateUserChirpyRedHandler)

	fullAddress := fmt.Sprintf("%v:%v", addr, port)
	httpServer := &http.Server{
		Handler: mux,
		Addr:    fullAddress,
	}

	log.Printf("go server listening on: %v\n", httpServer.Addr)
	log.Fatal(httpServer.ListenAndServe())
}
