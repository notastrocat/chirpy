package database

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestCreateUserParamsFields verifies CreateUserParams struct initialization
func TestCreateUserParamsFields(t *testing.T) {
	email := "test@example.com"
	hashedPassword := "hashed123"

	params := CreateUserParams{
		Email:          email,
		HashedPassword: hashedPassword,
	}

	if params.Email != email {
		t.Errorf("expected Email %q, got %q", email, params.Email)
	}

	if params.HashedPassword != hashedPassword {
		t.Errorf("expected HashedPassword %q, got %q", hashedPassword, params.HashedPassword)
	}
}

// TestCreateUserParamsEmptyEmail verifies params can have empty email
func TestCreateUserParamsEmptyEmail(t *testing.T) {
	params := CreateUserParams{
		Email:          "",
		HashedPassword: "hash",
	}

	if params.Email != "" {
		t.Error("expected empty email")
	}
}

// TestCreateUserParamsEmptyPassword verifies params can have empty password
func TestCreateUserParamsEmptyPassword(t *testing.T) {
	params := CreateUserParams{
		Email:          "test@example.com",
		HashedPassword: "",
	}

	if params.HashedPassword != "" {
		t.Error("expected empty password")
	}
}

// TestCreateChirpParamsFields verifies CreateChirpParams struct initialization
func TestCreateChirpParamsFields(t *testing.T) {
	body := "This is a test chirp"
	userID := uuid.New()

	params := CreateChirpParams{
		Body:   body,
		UserID: userID,
	}

	if params.Body != body {
		t.Errorf("expected Body %q, got %q", body, params.Body)
	}

	if params.UserID != userID {
		t.Errorf("expected UserID %v, got %v", userID, params.UserID)
	}
}

// TestCreateChirpParamsEmptyBody verifies params can have empty body
func TestCreateChirpParamsEmptyBody(t *testing.T) {
	userID := uuid.New()

	params := CreateChirpParams{
		Body:   "",
		UserID: userID,
	}

	if params.Body != "" {
		t.Error("expected empty body")
	}
}

// TestCreateChirpParamsNilUserID verifies params can have nil UserID
func TestCreateChirpParamsNilUserID(t *testing.T) {
	params := CreateChirpParams{
		Body:   "body",
		UserID: uuid.Nil,
	}

	if params.UserID != uuid.Nil {
		t.Error("expected nil UserID")
	}
}

// TestCreateChirpParamsWithLongBody verifies params with very long body
func TestCreateChirpParamsWithLongBody(t *testing.T) {
	longBody := ""
	for i := 0; i < 10000; i++ {
		longBody += "a"
	}
	userID := uuid.New()

	params := CreateChirpParams{
		Body:   longBody,
		UserID: userID,
	}

	if len(params.Body) != 10000 {
		t.Errorf("expected body length 10000, got %d", len(params.Body))
	}
}

// TestCreateUserParamsWithSpecialCharacters verifies params with special chars
func TestCreateUserParamsWithSpecialCharacters(t *testing.T) {
	email := "test+tag@sub.example.co.uk"
	hashedPassword := "$2a$12$R9h/cIPz0gi.URNNX3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jWMUW"

	params := CreateUserParams{
		Email:          email,
		HashedPassword: hashedPassword,
	}

	if params.Email != email {
		t.Errorf("expected Email %q, got %q", email, params.Email)
	}

	if params.HashedPassword != hashedPassword {
		t.Errorf("expected HashedPassword %q, got %q", hashedPassword, params.HashedPassword)
	}
}

// TestCreateChirpParamsWithSpecialCharacters verifies params with special chars
func TestCreateChirpParamsWithSpecialCharacters(t *testing.T) {
	body := "Hello! This is a chirp with @mentions, #hashtags, and emoji 🎉"
	userID := uuid.New()

	params := CreateChirpParams{
		Body:   body,
		UserID: userID,
	}

	if params.Body != body {
		t.Errorf("expected Body %q, got %q", body, params.Body)
	}
}

// TestCreateRefreshTokenParamsFields verifies CreateRefreshTokenParams struct initialization
func TestCreateRefreshTokenParamsFields(t *testing.T) {
	token := "test-refresh-token"
	userID := uuid.New()
	expiresAt := time.Now().Add(60 * 24 * time.Hour)

	params := CreateRefreshTokenParams{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}

	if params.Token != token {
		t.Errorf("expected Token %q, got %q", token, params.Token)
	}

	if params.UserID != userID {
		t.Errorf("expected UserID %v, got %v", userID, params.UserID)
	}

	if params.ExpiresAt != expiresAt {
		t.Errorf("expected ExpiresAt %v, got %v", expiresAt, params.ExpiresAt)
	}
}

// TestCreateRefreshTokenParamsNilUserID tests params with nil UserID
func TestCreateRefreshTokenParamsNilUserID(t *testing.T) {
	params := CreateRefreshTokenParams{
		Token:     "token",
		UserID:    uuid.Nil,
		ExpiresAt: time.Now(),
	}

	if params.UserID != uuid.Nil {
		t.Error("expected nil UserID")
	}
}

// TestCreateRefreshTokenParamsEmptyToken tests params with empty token
func TestCreateRefreshTokenParamsEmptyToken(t *testing.T) {
	params := CreateRefreshTokenParams{
		Token:     "",
		UserID:    uuid.New(),
		ExpiresAt: time.Now(),
	}

	if params.Token != "" {
		t.Error("expected empty token")
	}
}

// TestRefreshTokenModelFields tests RefreshToken struct fields
func TestRefreshTokenModelFields(t *testing.T) {
	token := "test-token"
	userID := uuid.New()
	now := time.Now()

	refreshToken := RefreshToken{
		Token:     token,
		UserID:    userID,
		CreatedAt: now,
		UpdatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
		RevokedAt: sql.NullTime{},
	}

	if refreshToken.Token != token {
		t.Errorf("expected Token %q, got %q", token, refreshToken.Token)
	}

	if refreshToken.UserID != userID {
		t.Errorf("expected UserID %v, got %v", userID, refreshToken.UserID)
	}

	if refreshToken.CreatedAt != now {
		t.Errorf("expected CreatedAt %v, got %v", now, refreshToken.CreatedAt)
	}

	if refreshToken.UpdatedAt != now {
		t.Errorf("expected UpdatedAt %v, got %v", now, refreshToken.UpdatedAt)
	}

	if refreshToken.RevokedAt.Valid {
		t.Error("expected RevokedAt to be nil")
	}
}

// TestRefreshTokenModelFieldsWithRevocation tests RefreshToken with revocation time
func TestRefreshTokenModelFieldsWithRevocation(t *testing.T) {
	token := "test-token"
	userID := uuid.New()
	now := time.Now()
	revokedAt := now.Add(10 * time.Minute)

	refreshToken := RefreshToken{
		Token:     token,
		UserID:    userID,
		CreatedAt: now,
		UpdatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
		RevokedAt: sql.NullTime{Time: revokedAt, Valid: true},
	}

	if !refreshToken.RevokedAt.Valid {
		t.Error("expected RevokedAt to be valid")
	}

	if refreshToken.RevokedAt.Time != revokedAt {
		t.Errorf("expected RevokedAt time %v, got %v", revokedAt, refreshToken.RevokedAt.Time)
	}
}
