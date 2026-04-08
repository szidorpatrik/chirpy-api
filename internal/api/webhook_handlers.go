package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/szidorpatrik/go-server/internal/auth"
	"github.com/szidorpatrik/go-server/internal/database"
)

func GetWebhookEvents() map[string]bool {
	return map[string]bool{
		"user.upgraded": true,
	}
}

func (cfg *ApiConfig) UpdateUserChirpyRedHandler(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	if apiKey != cfg.PolkaKey {
		RespondWithError(w, http.StatusUnauthorized, "Invalid API key")
		return
	}

	var req RequestPolkaWebhook
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	events := GetWebhookEvents()

	if _, ok := events[req.Event]; !ok {
		RespondWithJSON(w, http.StatusNoContent, "")
		return
	}

	switch req.Event {
	case "user.upgraded":
		userId, err := uuid.Parse(req.Data.UserId)
		if err != nil {
			RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
			return
		}

		params := database.UpdateUserChirpyRedParams{
			ID:          userId,
			IsChirpyRed: true,
		}

		if _, err := cfg.DbQueries.UpdateUserChirpyRed(r.Context(), params); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				RespondWithError(w, http.StatusNotFound, "User not found")
				return
			}
			RespondWithError(w, http.StatusInternalServerError, "Could not update user")
			return
		}
		RespondWithJSON(w, http.StatusNoContent, "")
	}
}
