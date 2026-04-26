package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "my-secret-key"
	expiresIn := 1 * time.Hour

	token, err := MakeJWT(userID, tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	if token == "" {
		t.Error("expected non-empty token")
	}

	// Verify token structure (should be three parts separated by dots)
	parts := countTokenParts(token)
	if parts != 3 {
		t.Errorf("expected JWT to have 3 parts, got %d", parts)
	}
}

func TestMakeJWTWithDifferentExpiration(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret123"

	expirations := []time.Duration{
		15 * time.Minute,
		1 * time.Hour,
		24 * time.Hour,
		7 * 24 * time.Hour,
	}

	for _, expiration := range expirations {
		token, err := MakeJWT(userID, tokenSecret, expiration)
		if err != nil {
			t.Fatalf("MakeJWT with %v expiration failed: %v", expiration, err)
		}

		if token == "" {
			t.Errorf("expected token for expiration %v", expiration)
		}
	}
}

func TestMakeJWTDifferentTokens(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token1, _ := MakeJWT(userID, tokenSecret, expiresIn)
	time.Sleep(1100 * time.Millisecond) // Wait for at least 1 second to ensure different IssuedAt
	token2, _ := MakeJWT(userID, tokenSecret, expiresIn)

	if token1 == token2 {
		t.Error("tokens generated at different times should be different (due to IssuedAt)")
	}
}

func TestMakeJWTDifferentUsers(t *testing.T) {
	userID1 := uuid.New()
	userID2 := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token1, _ := MakeJWT(userID1, tokenSecret, expiresIn)
	token2, _ := MakeJWT(userID2, tokenSecret, expiresIn)

	if token1 == token2 {
		t.Error("tokens for different users should be different")
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "my-secret-key"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	validatedUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	if validatedUserID != userID {
		t.Errorf("expected userID %v, got %v", userID, validatedUserID)
	}
}

func TestValidateJWTWithWrongSecret(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret1"
	wrongSecret := "secret2"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	_, err := ValidateJWT(token, wrongSecret)
	if err == nil {
		t.Error("ValidateJWT should fail with wrong secret")
	}
}

func TestValidateJWTInvalidToken(t *testing.T) {
	tokenSecret := "secret"
	invalidToken := "invalid.token.here"

	_, err := ValidateJWT(invalidToken, tokenSecret)
	if err == nil {
		t.Error("ValidateJWT should fail with invalid token")
	}
}

func TestValidateJWTMalformedToken(t *testing.T) {
	tokenSecret := "secret"
	malformedTokens := []string{
		"notavalidtoken",
		"two.parts",
		"",
		"a.b.c.d",
		"header.",
		".payload.signature",
	}

	for _, malformedToken := range malformedTokens {
		_, err := ValidateJWT(malformedToken, tokenSecret)
		if err == nil {
			t.Errorf("ValidateJWT should fail with malformed token: %q", malformedToken)
		}
	}
}

func TestValidateJWTExpired(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := -1 * time.Second // Already expired

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	_, err := ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Error("ValidateJWT should fail for expired token")
	}
}

func TestValidateJWTEmptyToken(t *testing.T) {
	tokenSecret := "secret"

	_, err := ValidateJWT("", tokenSecret)
	if err == nil {
		t.Error("ValidateJWT should fail with empty token")
	}
}

func TestValidateJWTEmptySecret(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	// Try to validate with empty secret
	_, err := ValidateJWT(token, "")
	if err == nil {
		t.Error("ValidateJWT should fail when validating with empty secret (different from original)")
	}
}

func TestJWTRoundTrip(t *testing.T) {
	testCases := []struct {
		name      string
		userID    uuid.UUID
		secret    string
		expiresIn time.Duration
	}{
		{
			name:      "basic user",
			userID:    uuid.New(),
			secret:    "secret123",
			expiresIn: 1 * time.Hour,
		},
		{
			name:      "nil uuid",
			userID:    uuid.Nil,
			secret:    "another-secret",
			expiresIn: 24 * time.Hour,
		},
		{
			name:      "short expiration",
			userID:    uuid.New(),
			secret:    "short-lived",
			expiresIn: 5 * time.Minute,
		},
		{
			name:      "complex secret with special chars",
			userID:    uuid.New(),
			secret:    "s3cr3t!@#$%^&*()_+-={}[]|:;<>?,./",
			expiresIn: 1 * time.Hour,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			token, err := MakeJWT(tc.userID, tc.secret, tc.expiresIn)
			if err != nil {
				t.Fatalf("MakeJWT failed: %v", err)
			}

			validatedUserID, err := ValidateJWT(token, tc.secret)
			if err != nil {
				t.Fatalf("ValidateJWT failed: %v", err)
			}

			if validatedUserID != tc.userID {
				t.Errorf("expected userID %v, got %v", tc.userID, validatedUserID)
			}
		})
	}
}

func TestJWTTokenIssuer(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	// Parse token to verify issuer claim
	claims := &jwt.RegisteredClaims{}
	jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(tokenSecret), nil
	})

	if claims.Issuer != "chirpy-access" {
		t.Errorf("expected issuer 'chirpy-access', got %q", claims.Issuer)
	}
}

func TestJWTMultipleValidations(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	// Validate the same token multiple times
	for i := 0; i < 5; i++ {
		validatedUserID, err := ValidateJWT(token, tokenSecret)
		if err != nil {
			t.Fatalf("ValidateJWT attempt %d failed: %v", i+1, err)
		}

		if validatedUserID != userID {
			t.Errorf("attempt %d: expected userID %v, got %v", i+1, userID, validatedUserID)
		}
	}
}

func TestJWTTamperedToken(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	// Tamper with the token by modifying one character
	if len(token) > 0 {
		tamperedToken := token[:len(token)-1] + "X"

		_, err := ValidateJWT(tamperedToken, tokenSecret)
		if err == nil {
			t.Error("ValidateJWT should fail with tampered token")
		}
	}
}

func TestJWTTokenSize(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secret"
	expiresIn := 1 * time.Hour

	token, _ := MakeJWT(userID, tokenSecret, expiresIn)

	// JWT tokens should be reasonably sized (not too short, not excessively long)
	if len(token) < 50 {
		t.Error("JWT token seems too short")
	}

	if len(token) > 2000 {
		t.Error("JWT token seems too long")
	}
}

// TestMakeRefreshToken tests refresh token generation
func TestMakeRefreshToken(t *testing.T) {
	token := MakeRefreshToken()

	if token == "" {
		t.Error("expected non-empty refresh token")
	}

	// Refresh token should be 64 characters (32 bytes hex encoded)
	if len(token) != 64 {
		t.Errorf("expected refresh token length 64, got %d", len(token))
	}

	// Should be valid hex
	for _, char := range token {
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')) {
			t.Errorf("refresh token contains invalid hex character: %c", char)
		}
	}
}

// TestMakeRefreshTokenUnique tests that refresh tokens are unique
func TestMakeRefreshTokenUnique(t *testing.T) {
	token1 := MakeRefreshToken()
	token2 := MakeRefreshToken()

	if token1 == token2 {
		t.Error("refresh tokens should be unique")
	}
}

// TestMakeRefreshTokenMultiple tests generating multiple refresh tokens
func TestMakeRefreshTokenMultiple(t *testing.T) {
	tokens := make(map[string]bool)

	for i := 0; i < 100; i++ {
		token := MakeRefreshToken()
		if tokens[token] {
			t.Errorf("duplicate refresh token generated at iteration %d", i)
		}
		tokens[token] = true
	}

	if len(tokens) != 100 {
		t.Errorf("expected 100 unique tokens, got %d", len(tokens))
	}
}

// TestGetBearerToken tests extracting bearer token from header
func TestGetBearerToken(t *testing.T) {
	header := make(map[string][]string)
	token := "test-token-value"
	header["Authorization"] = []string{"Bearer " + token}

	result, err := GetBearerToken(header)
	if err != nil {
		t.Fatalf("GetBearerToken failed: %v", err)
	}

	if result != token {
		t.Errorf("expected token %q, got %q", token, result)
	}
}

// TestGetBearerTokenMissingHeader tests error when header is missing
func TestGetBearerTokenMissingHeader(t *testing.T) {
	header := make(map[string][]string)

	_, err := GetBearerToken(header)
	if err == nil {
		t.Error("expected error for missing authorization header")
	}
}

// TestGetBearerTokenEmptyHeader tests error when header is empty
func TestGetBearerTokenEmptyHeader(t *testing.T) {
	header := make(map[string][]string)
	header["Authorization"] = []string{""}

	_, err := GetBearerToken(header)
	if err == nil {
		t.Error("expected error for empty authorization header")
	}
}

// TestGetBearerTokenInvalidFormat tests error for invalid format
func TestGetBearerTokenInvalidFormat(t *testing.T) {
	testCases := []string{
		"Basic dGVzdDp0ZXN0",   // Basic auth instead of Bearer
		"Bearer",               // Missing space and token
		"BearerToken",          // No space between Bearer and token
		"token-without-bearer", // No Bearer prefix
	}

	for _, authHeader := range testCases {
		header := make(map[string][]string)
		header["Authorization"] = []string{authHeader}

		_, err := GetBearerToken(header)
		if err == nil {
			t.Errorf("expected error for auth header: %q", authHeader)
		}
	}
}

// TestGetBearerTokenEmptyToken tests bearer token with just space (empty token)
func TestGetBearerTokenEmptyToken(t *testing.T) {
	header := make(map[string][]string)
	header["Authorization"] = []string{"Bearer "}

	token, err := GetBearerToken(header)
	if err != nil {
		t.Fatalf("GetBearerToken failed: %v", err)
	}

	if token != "" {
		t.Errorf("expected empty token, got %q", token)
	}
}

// TestGetBearerTokenWithSpecialCharacters tests bearer token with special chars
func TestGetBearerTokenWithSpecialCharacters(t *testing.T) {
	specialTokens := []string{
		"abc.def.ghi", // JWT-like token
		"token-with-dashes",
		"token_with_underscores",
		"token=with=equals",
		"token+with+plus",
	}

	for _, token := range specialTokens {
		header := make(map[string][]string)
		header["Authorization"] = []string{"Bearer " + token}

		result, err := GetBearerToken(header)
		if err != nil {
			t.Fatalf("GetBearerToken failed for token %q: %v", token, err)
		}

		if result != token {
			t.Errorf("expected token %q, got %q", token, result)
		}
	}
}

// Helper function to count JWT parts
func countTokenParts(token string) int {
	count := 1
	for _, char := range token {
		if char == '.' {
			count++
		}
	}
	return count
}
