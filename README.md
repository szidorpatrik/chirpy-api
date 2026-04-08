# Chirpy API

Welcome to the Chirpy API!

This is the backend service for the Chirpy application, built with Go.

## Environment Setup

Clone the repository and navigate to the project directory:

```bash
git clone https://github.com/szidorpatrik/chirpy-api && cd chirpy-api
```

To run this project locally, create or copy `.env-example` to a `.env` file in the root directory based on the following configuration:

```env
DB_URL="postgres://postgres:@localhost:5432/chirpy?sslmode=disable"
PLATFORM="dev"
PORT="8080"
LISTEN_ADDR="0.0.0.0"

# Use this command to generate a secret: openssl rand -base64 64
JWT_SECRET="YOUR_SECRET_KEY"
POLKA_KEY="YOUR_POLKA_API_KEY"
```

## Running the Server

```bash
go run .
```

Or build and run the executable:

```bash
go build && ./go-server
```

## API Endpoints

### Health & Admin

Endpoints used for server health checks and administrative metrics.

| Method | Endpoint | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/healthz` | Returns `OK` if the server is running successfully. | None |
| `GET` | `/admin/metrics` | Returns an HTML page displaying the total number of visits. | None |
| `POST`| `/admin/reset` | Resets the metrics counter and database users (Only available when `PLATFORM=dev`). | None |

### Authentication

Endpoints for logging in and managing session tokens.

| Method | Endpoint | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/login` | Authenticates a user. Requires `email` and `password` in the JSON body. Returns a JWT and a Refresh Token. | None |
| `POST` | `/api/refresh` | Generates a new JWT access token. | Bearer (Refresh Token) |
| `POST` | `/api/revoke` | Revokes the provided active refresh token. | Bearer (Refresh Token) |

### Users

Endpoints for creating and managing user accounts.

| Method | Endpoint | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/users` | Creates a new user. Requires `email` and `password` in the JSON body. | None |
| `GET` | `/api/users` | Retrieves a list of all users. | None |
| `PUT` | `/api/users` | Updates an existing user's `email` and `password`. | Bearer (JWT) |

### Chirps

Endpoints for creating, fetching, and deleting messages (Chirps).

| Method | Endpoint | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/chirps` | Retrieves chirps. Supports optional `author_id` and `sort` (`asc`/`desc`) query parameters. | None |
| `GET` | `/api/chirps/{chirpID}` | Retrieves a specific chirp by its unique ID. | None |
| `POST` | `/api/chirps` | Creates a new chirp. Requires `body` in the JSON body. Maximum 140 characters. | Bearer (JWT) |
| `POST` | `/api/validate_chirp` | Validates a chirp's body length and masks profanity. Returns the cleaned text. | None |
| `DELETE`| `/api/chirps/{chirpID}` | Deletes a specific chirp. The authenticated user must be the author of the chirp. | Bearer (JWT) |

### Webhooks

Endpoints for external service integrations.

| Method | Endpoint | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/polka/webhooks` | Webhook receiver for Polka. Upgrades a user to "Chirpy Red" status upon receiving the `user.upgraded` event. | ApiKey (`POLKA_KEY`) |
