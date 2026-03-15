package main

import "sync/atomic"

type apiConfig struct {
	fileServerHits atomic.Int32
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
