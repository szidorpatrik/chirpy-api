package api

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/google/uuid"
	"github.com/szidorpatrik/go-server/internal/auth"
	"github.com/szidorpatrik/go-server/internal/database"
)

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

	res := getChirpResponse(chirp)
	RespondWithJSON(w, http.StatusCreated, res)
}

func (cfg *ApiConfig) GetChirpsHandler(w http.ResponseWriter, r *http.Request) {
	var res []Chirp
	authorIdParam := r.URL.Query().Get("author_id")

	if authorIdParam != "" {
		authorId, err := uuid.Parse(authorIdParam)
		if err != nil {
			RespondWithError(w, http.StatusBadRequest, "Invalid author_id parameter")
			return
		}

		chirps, err := cfg.DbQueries.GetChirpsByUserId(r.Context(), authorId)
		if err != nil {
			RespondWithError(w, http.StatusInternalServerError, "Failed to fetch chirps")
			return
		}

		res = getChirpSliceResponse(chirps)
	} else {
		chirps, err := cfg.DbQueries.GetChirps(r.Context())
		if err != nil {
			RespondWithError(w, http.StatusInternalServerError, "Failed to fetch chirps")
			return
		}
		res = getChirpSliceResponse(chirps)
	}

	sortParam := r.URL.Query().Get("sort")
	if sortParam == "" || sortParam == "asc" {
		RespondWithJSON(w, http.StatusOK, res)
		return
	}

	if sortParam == "desc" {
		sort.Slice(res, func(i, j int) bool {
			return res[i].CreatedAt.After(res[j].CreatedAt)
		})
		RespondWithJSON(w, http.StatusOK, res)
		return
	}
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

	res := getChirpResponse(chirp)
	RespondWithJSON(w, http.StatusOK, res)
}

func (cfg *ApiConfig) DeleteChirpHandler(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	userId, err := auth.ValidateJWT(token, cfg.JwtSecret)
	if err != nil {
		RespondWithError(w, http.StatusForbidden, err.Error())
		return
	}

	param := r.PathValue("chirpID")
	chirpId, err := uuid.Parse(param)
	if err != nil {
		RespondWithError(w, http.StatusForbidden, "Invalid chirp id")
		return
	}

	chirp, err := cfg.DbQueries.GetChirpById(r.Context(), chirpId)
	if err != nil {
		RespondWithError(w, http.StatusForbidden, "Chirp not found")
		return
	}

	if chirp.UserID != userId {
		RespondWithError(w, http.StatusForbidden, "Not the owner of the chirp")
		return
	}

	if err := cfg.DbQueries.DeleteChirp(r.Context(), chirpId); err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete chirp")
		return
	}

	RespondWithJSON(w, http.StatusNoContent, "")
}
