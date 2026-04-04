package auth

import (
	"github.com/google/uuid"
	"net/http"
	"testing"
	"time"
)

// TestPasswordHashing verifies the HashPassword and CheckPasswordHash functions.
func TestPasswordHashing(t *testing.T) {
	password := "my_super_secure_password"

	// 1. Test successful hashing
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error while hashing password, got: %v", err)
	}
	if hash == "" {
		t.Fatal("expected a non-empty hash string to be returned")
	}

	// 2. Test checking the hash with the correct password
	match, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("expected no error while checking correct password, got: %v", err)
	}
	if !match {
		t.Error("expected the correct password to match the hash")
	}

	// 3. Test checking the hash with an incorrect password
	wrongPassword := "wrong_password"
	match, err = CheckPasswordHash(wrongPassword, hash)
	if err != nil {
		t.Fatalf("expected no error while checking incorrect password, got: %v", err)
	}
	if match {
		t.Error("expected the wrong password to NOT match the hash")
	}
}

// TestJWTProcessing verifies the MakeJWT and ValidateJWT functions.
func TestJWTProcessing(t *testing.T) {
	// Setup mock data for our JWT tests
	userID := uuid.New()
	secret := "my_secret_signing_key"
	expiresIn := time.Minute * 15

	// 1. Test successful JWT creation
	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Fatalf("expected no error while making JWT, got: %v", err)
	}
	if token == "" {
		t.Fatal("expected a non-empty token string to be returned")
	}

	// 2. Test successful JWT validation
	validatedID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("expected no error while validating JWT, got: %v", err)
	}
	if validatedID != userID {
		t.Errorf("expected validated ID to be %v, got %v", userID, validatedID)
	}

	// 3. Test validation with the wrong secret key
	wrongSecret := "wrong_secret_key"
	_, err = ValidateJWT(token, wrongSecret)
	if err == nil {
		t.Error("expected an error when validating JWT with the wrong secret key")
	}

	// 4. Test validation of an expired token
	// We create a token that expired 1 hour ago by using a negative time duration
	expiredToken, err := MakeJWT(userID, secret, -time.Hour)
	if err != nil {
		t.Fatalf("expected no error while making an expired JWT, got: %v", err)
	}

	_, err = ValidateJWT(expiredToken, secret)
	if err == nil {
		t.Error("expected an error when validating an expired JWT")
	}
}

// TestGetBearerToken verifies that we can extract a token from HTTP headers safely.
func TestGetBearerToken(t *testing.T) {
	// 1. Define our table of test cases
	tests := []struct {
		name          string
		headers       http.Header
		expectedToken string
		expectError   bool
	}{
		{
			name: "Valid Bearer Token",
			headers: http.Header{
				"Authorization": []string{"Bearer my_secret_token_123"},
			},
			expectedToken: "my_secret_token_123",
			expectError:   false,
		},
		{
			name:          "Missing Authorization Header",
			headers:       http.Header{}, // Empty headers
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Missing Token String",
			headers: http.Header{
				"Authorization": []string{"Bearer "},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Malformed Header Type",
			headers: http.Header{
				"Authorization": []string{"Basic some_other_auth_scheme"},
			},
			expectedToken: "",
			expectError:   true,
		},
	}

	// 2. Loop through the table and run each test
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token, err := GetBearerToken(tc.headers)

			// Check if we expected an error but didn't get one
			if tc.expectError && err == nil {
				t.Fatalf("expected an error but got none")
			}
			
			// Check if we didn't expect an error but got one anyway
			if !tc.expectError && err != nil {
				t.Fatalf("expected no error but got: %v", err)
			}
			
			// Check if the extracted token matches our expectation
			if token != tc.expectedToken {
				t.Errorf("expected token %q, got %q", tc.expectedToken, token)
			}
		})
	}
}
