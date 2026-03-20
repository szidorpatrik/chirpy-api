package api

import (
	"sync/atomic"

	"github.com/szidorpatrik/go-server/database"
)

type ApiConfig struct {
	FileServerHits atomic.Int32
	DbQueries      *database.Queries
}

type RequestChirp struct {
	Body string `json:"body"`
}

type ResponseChirpValid struct {
	CleanedBody string `json:"cleaned_body"`
}

type ResponseChirpInvalid struct {
	Error string `json:"error"`
}
