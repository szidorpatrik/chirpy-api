package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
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
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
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
			Id:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		}
	}
	RespondWithJSON(w, http.StatusOK, res)
}

func (cfg *ApiConfig) CreateChirpsHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestCreateChirp
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	userId, err := auth.ValidateJWT(bearerToken, cfg.JwtSecret)
	if err != nil {
		fmt.Printf("Token validation failed: error: %v; user ID: %v\n", err, userId)
		RespondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	chirpParams := database.CreateChirpParams{
		UserID: userId,
		Body:   req.Body,
	}
	chirp, err := cfg.DbQueries.CreateChirp(r.Context(), chirpParams)

	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create chirp")
		return
	}

	res := Chirp{
		Id:        chirp.ID,
		UserId:    chirp.UserID,
		Body:      chirp.Body,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
	}
	RespondWithJSON(w, http.StatusCreated, res)
}

func (cfg *ApiConfig) GetChirpsHandler(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.DbQueries.GetChirps(r.Context())
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to fetch chirps")
		return
	}

	res := make([]Chirp, len(chirps))
	for i, chirp := range chirps {
		res[i] = Chirp{
			Id:        chirp.ID,
			UserId:    chirp.UserID,
			Body:      chirp.Body,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
		}
	}
	RespondWithJSON(w, http.StatusOK, res)
}

func (cfg *ApiConfig) GetChirpByIdHandler(w http.ResponseWriter, r *http.Request) {
	param := r.PathValue("chirpID")
	chirpId, err := uuid.Parse(param)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid chirp ID")
		return
	}

	chirp, err := cfg.DbQueries.GetChirpById(r.Context(), chirpId)
	if err != nil {
		RespondWithError(w, http.StatusNotFound, "Failed to fetch chirp")
		return
	}

	res := Chirp{
		Id:        chirp.ID,
		UserId:    chirp.UserID,
		Body:      chirp.Body,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
	}
	RespondWithJSON(w, http.StatusOK, res)
}
