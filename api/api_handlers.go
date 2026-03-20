package api

import (
	"encoding/json"
	_ "github.com/lib/pq"
	"net/http"
)

func (cfg *ApiConfig) HealthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK\n"))
}

func (cfg *ApiConfig) ValidateChirpHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestChirp
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var response ResponseChirpValid
	if len(req.Body) == 0 {
		response.CleanedBody = ""
		RespondWithError(w, http.StatusBadRequest, "Chirp cannot be empty")
		return
	}
	if len(req.Body) > 140 {
		response.CleanedBody = ""
		RespondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	response.CleanedBody = CleanChirpBody(req.Body)
	RespondWithJSON(w, http.StatusOK, response)
}

func (cfg *ApiConfig) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestCreateUser
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	user, err := cfg.DbQueries.CreateUser(r.Context(), req.Email)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}
	res := User{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	RespondWithJSON(w, http.StatusCreated, res)
}
