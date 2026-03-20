package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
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
	cfg := &apiConfig{
		dbQueries: dbQueries,
	}
	mux := http.NewServeMux()

	// Static file server
	fileServerHandler := http.StripPrefix("/app/", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", cfg.middlewareMetricsInt(fileServerHandler))

	// API endpoints
	mux.HandleFunc("GET /api/healthz", cfg.healthzHandler)
	mux.HandleFunc("POST /api/validate_chirp", cfg.validateChirpHandler)

	// Admin endpoints
	mux.HandleFunc("GET /admin/metrics", cfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", cfg.resetMetricsHandler)

	httpServer := &http.Server{
		Handler: mux,
		Addr:    "0.0.0.0:8080",
	}

	log.Printf("go server listening on: %v\n", httpServer.Addr)
	log.Fatal(httpServer.ListenAndServe())
}

func (cfg *apiConfig) middlewareMetricsInt(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Cache-Control", "no-cache")
		cfg.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte(fmt.Sprintf(`
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>
`, cfg.fileServerHits.Load())))
}

func (cfg *apiConfig) resetMetricsHandler(w http.ResponseWriter, r *http.Request) {
	cfg.fileServerHits.Swap(0)
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK\n"))
}

func (cfg *apiConfig) validateChirpHandler(w http.ResponseWriter, r *http.Request) {
	var req requestChirp
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var response responseChirpValid
	if len(req.Body) == 0 {
		response.CleanedBody = ""
		respondWithError(w, http.StatusBadRequest, "Chirp cannot be empty")
		return
	}
	if len(req.Body) > 140 {
		response.CleanedBody = ""
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	response.CleanedBody = cleanChirpBody(req.Body)
	respondWithJSON(w, http.StatusOK, response)
}
