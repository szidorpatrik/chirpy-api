package api

import (
	"encoding/json"
	"net/http"

	_ "github.com/lib/pq"
	"github.com/szidorpatrik/go-server/auth"
	"github.com/szidorpatrik/go-server/database"
)

func (cfg *ApiConfig) HealthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK\n"))
}

func (cfg *ApiConfig) ValidateChirpHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestChirpValidate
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
	var req RequestUser
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Password == "" {
		RespondWithError(w, http.StatusBadRequest, "Password is required")
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	userParams := database.CreateUserParams{
		Email:          req.Email,
		HashedPassword: hashedPassword,
	}

	user, err := cfg.DbQueries.CreateUser(r.Context(), userParams)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	res := User{
		Id:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	RespondWithJSON(w, http.StatusCreated, res)
}

func (cfg *ApiConfig) GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := cfg.DbQueries.GetUsers(r.Context())
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	res := make([]User, len(users))
	for i, user := range users {
		res[i] = User{
			Id:          user.ID,
			CreatedAt:   user.CreatedAt,
			UpdatedAt:   user.UpdatedAt,
			Email:       user.Email,
			IsChirpyRed: user.IsChirpyRed,
		}
	}
	RespondWithJSON(w, http.StatusOK, res)
}
