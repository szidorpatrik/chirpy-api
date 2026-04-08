package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/szidorpatrik/go-server/internal/database"
)

func RespondWithError(w http.ResponseWriter, code int, msg string) {
	response := ResponseChirpInvalid{
		Error: msg,
	}
	payload, err := json.Marshal(response)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json")
	w.Write(payload)
}

func RespondWithJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Something went wrong")
	}
	w.Write(payloadBytes)
}

func CleanChirpBody(body string) string {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	fields := strings.Fields(body)
	result := make([]string, len(fields))

	for i, word := range fields {
		current := strings.ToLower(word)
		if slices.Contains(badWords, current) {
			current = "****"
			result[i] = current
			continue
		}
		result[i] = word
	}
	return strings.Join(result, " ")
}

func getChirpSliceResponse(chirps []database.Chirp) []Chirp {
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
	return res
}

func getChirpResponse(chirp database.Chirp) Chirp {
	return Chirp{
		Id:        chirp.ID,
		UserId:    chirp.UserID,
		Body:      chirp.Body,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
	}
}

func getUserResponse(user database.User) User {
	return User{
		Id:          user.ID,
		Email:       user.Email,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		IsChirpyRed: user.IsChirpyRed,
	}
}
