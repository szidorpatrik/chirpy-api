package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/szidorpatrik/go-server/auth"
	"github.com/szidorpatrik/go-server/database"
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
	token, err := auth.MakeJWT(user.ID, cfg.JwtSecret, tokenExpiresIn)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	refreshToken := auth.MakeRefreshToken()
	params := database.CreateRefreshTokenParams{
		UserID: user.ID,
		Token:  refreshToken,
	}
	if _, err := cfg.DbQueries.CreateRefreshToken(r.Context(), params); err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create refresh token")
		return
	}

	res := User{
		Id:           user.ID,
		Email:        user.Email,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Token:        token,
		RefreshToken: refreshToken,
	}
	RespondWithJSON(w, http.StatusOK, res)
}

func (cfg *ApiConfig) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	refreshToken, err := cfg.DbQueries.GetRefreshTokenByToken(r.Context(), bearerToken)
	if err != nil || !checkRefreshTokenValid(refreshToken) {
		RespondWithError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	newToken, err := auth.MakeJWT(refreshToken.UserID, cfg.JwtSecret, time.Minute*60)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to generate new token")
		return
	}

	res := ResponseJwt{
		Token: newToken,
	}
	RespondWithJSON(w, http.StatusOK, res)
}

func (cfg *ApiConfig) RevokeRefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	refreshToken, err := cfg.DbQueries.GetRefreshTokenByToken(r.Context(), bearerToken)
	if err != nil || !checkRefreshTokenValid(refreshToken) {
		RespondWithError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	if err := cfg.DbQueries.RevokeRefreshToken(r.Context(), refreshToken.Token); err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to revoke refresh token")
		return
	}

	RespondWithJSON(w, http.StatusNoContent, "")
}

func checkRefreshTokenValid(token database.RefreshToken) bool {
	return !token.RevokedAt.Valid && !token.ExpiresAt.Before(time.Now())
}
