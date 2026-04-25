package database

import (
	"testing"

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
