package main

import (
	"database/sql"
	"fmt"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/szidorpatrik/go-server/api"
	"github.com/szidorpatrik/go-server/database"
	"log"
	"net/http"
	"os"
)

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)
	cfg := &api.ApiConfig{
		DbQueries: dbQueries,
		Platform:  os.Getenv("PLATFORM"),
	}
	mux := http.NewServeMux()

	// Static file server
	fileServerHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", cfg.MiddlewareMetricsInt(fileServerHandler))

	// API endpoints
	mux.HandleFunc("GET /api/healthz", cfg.HealthzHandler)
	mux.HandleFunc("POST /api/validate_chirp", cfg.ValidateChirpHandler)
	mux.HandleFunc("POST /api/users", cfg.CreateUserHandler)

	// Admin endpoints
	mux.HandleFunc("GET /admin/metrics", cfg.MetricsHandler)
	mux.HandleFunc("POST /admin/reset", cfg.ResetMetricsHandler)

	httpServer := &http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf("%v:%v", os.Getenv("LISTEN_ADDR"), os.Getenv("PORT")),
	}

	log.Printf("go server listening on: %v\n", httpServer.Addr)
	log.Fatal(httpServer.ListenAndServe())
}
