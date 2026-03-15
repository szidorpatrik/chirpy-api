package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	response := responseChirpInvalid{
		Error: msg,
	}
	payload, err := json.Marshal(response)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json")
	w.Write(payload)
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
	}
	w.Write(payloadBytes)
}

func cleanChirpBody(body string) string {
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
