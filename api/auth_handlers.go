package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/szidorpatrik/go-server/auth"
)

func (cfg *ApiConfig) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestUser
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := cfg.DbQueries.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	passwordMatch, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)
	if err != nil || !passwordMatch {
		RespondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	tokenExpiresIn := time.Minute * 60
	if req.ExpiresInSeconds > 0 && req.ExpiresInSeconds < int64(time.Minute)*60 {
		tokenExpiresIn = time.Duration(req.ExpiresInSeconds) * time.Second
	}

	token, err := auth.MakeJWT(user.ID, cfg.JwtSecret, tokenExpiresIn)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	res := User{
		Id:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Token:     token,
	}

	RespondWithJSON(w, http.StatusOK, res)
}
