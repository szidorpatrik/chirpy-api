package api

import (
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/szidorpatrik/go-server/database"
)

type ApiConfig struct {
	Platform       string
	FileServerHits atomic.Int32
	DbQueries      *database.Queries
	JwtSecret      string
}

type RequestChirpValidate struct {
	Body string `json:"body"`
}

type ResponseChirpValid struct {
	CleanedBody string `json:"cleaned_body"`
}

type ResponseChirpInvalid struct {
	Error string `json:"error"`
}

type RequestUser struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	ExpiresInSeconds int64  `json:"expires_in_seconds,omitempty"`
}

type User struct {
	Id             uuid.UUID `json:"id"`
	Email          string    `json:"email"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Token          string    `json:"token,omitempty"`
	HashedPassword string    `json:"-"`
}

type RequestCreateChirp struct {
	UserId uuid.UUID `json:"user_id"`
	Body   string    `json:"body"`
}

type Chirp struct {
	Id        uuid.UUID `json:"id"`
	UserId    uuid.UUID `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
