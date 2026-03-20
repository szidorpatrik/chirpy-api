package main

import (
	"sync/atomic"

	"github.com/szidorpatrik/go-server/database"
)

type apiConfig struct {
	fileServerHits atomic.Int32
	dbQueries      *database.Queries
}

type requestChirp struct {
	Body string `json:"body"`
}

type responseChirpValid struct {
	CleanedBody string `json:"cleaned_body"`
}

type responseChirpInvalid struct {
	Error string `json:"error"`
}
