package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// TestCreateChirpSuccess verifies successful chirp creation
func TestCreateChirpSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	body := "This is a test chirp"
	userID := uuid.New()
	chirpID := uuid.New()
	now := time.Now().UTC()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(chirpID, now, now, body, userID)

	mock.ExpectQuery("INSERT INTO chirps").
		WithArgs(body, userID).
		WillReturnRows(rows)

	queries := New(db)
	chirp, err := queries.CreateChirp(context.Background(), CreateChirpParams{
		Body:   body,
		UserID: userID,
	})

	if err != nil {
		t.Fatalf("CreateChirp failed: %v", err)
	}

	if chirp.Body != body {
		t.Errorf("expected body %q, got %q", body, chirp.Body)
	}

	if chirp.UserID != userID {
		t.Errorf("expected userID %v, got %v", userID, chirp.UserID)
	}

	if chirp.ID == uuid.Nil {
		t.Error("expected non-nil chirp ID")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestCreateChirpWithEmptyBody verifies chirp creation with empty body
func TestCreateChirpWithEmptyBody(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	body := ""
	userID := uuid.New()
	chirpID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(chirpID, time.Now(), time.Now(), body, userID)

	mock.ExpectQuery("INSERT INTO chirps").
		WithArgs(body, userID).
		WillReturnRows(rows)

	queries := New(db)
	chirp, err := queries.CreateChirp(context.Background(), CreateChirpParams{
		Body:   body,
		UserID: userID,
	})

	if err != nil {
		t.Fatalf("CreateChirp should accept empty body: %v", err)
	}

	if chirp.Body != body {
		t.Errorf("expected body %q, got %q", body, chirp.Body)
	}
}

// TestCreateChirpQueryStructure verifies the parameters passed to database
func TestCreateChirpQueryStructure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	body := "Test chirp"
	userID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(uuid.New(), time.Now(), time.Now(), body, userID)

	mock.ExpectQuery("INSERT INTO chirps").
		WithArgs(body, userID).
		WillReturnRows(rows)

	queries := New(db)
	queries.CreateChirp(context.Background(), CreateChirpParams{
		Body:   body,
		UserID: userID,
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetAllChirpsSuccess verifies successful retrieval of all chirps
func TestGetAllChirpsSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	chirpCount := 3
	userID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(uuid.New(), time.Now(), time.Now(), "Chirp 1", userID).
		AddRow(uuid.New(), time.Now(), time.Now(), "Chirp 2", userID).
		AddRow(uuid.New(), time.Now(), time.Now(), "Chirp 3", userID)

	mock.ExpectQuery("SELECT id, created_at, updated_at, body, user_id FROM chirps").
		WillReturnRows(rows)

	queries := New(db)
	chirps, err := queries.GetAllChirps(context.Background())

	if err != nil {
		t.Fatalf("GetAllChirps failed: %v", err)
	}

	if len(chirps) != chirpCount {
		t.Errorf("expected %d chirps, got %d", chirpCount, len(chirps))
	}

	for _, chirp := range chirps {
		if chirp.ID == uuid.Nil {
			t.Error("expected non-nil chirp ID")
		}
		if chirp.Body == "" {
			t.Error("expected non-empty chirp body")
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetAllChirpsEmpty verifies retrieval when no chirps exist
func TestGetAllChirpsEmpty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"})

	mock.ExpectQuery("SELECT id, created_at, updated_at, body, user_id FROM chirps").
		WillReturnRows(rows)

	queries := New(db)
	chirps, err := queries.GetAllChirps(context.Background())

	if err != nil {
		t.Fatalf("GetAllChirps failed: %v", err)
	}

	if len(chirps) != 0 {
		t.Errorf("expected 0 chirps, got %d", len(chirps))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetAllChirpsDBError verifies error handling
func TestGetAllChirpsDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	expectedErr := errors.New("database error")

	mock.ExpectQuery("SELECT id, created_at, updated_at, body, user_id FROM chirps").
		WillReturnError(expectedErr)

	queries := New(db)
	_, err = queries.GetAllChirps(context.Background())

	if err == nil {
		t.Error("expected error during GetAllChirps")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetChirpByIDSuccess verifies successful retrieval of a chirp by ID
func TestGetChirpByIDSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	chirpID := uuid.New()
	userID := uuid.New()
	body := "Test chirp"
	now := time.Now().UTC()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(chirpID, now, now, body, userID)

	mock.ExpectQuery("SELECT id, created_at, updated_at, body, user_id FROM chirps").
		WithArgs(chirpID).
		WillReturnRows(rows)

	queries := New(db)
	chirp, err := queries.GetChirpByID(context.Background(), chirpID)

	if err != nil {
		t.Fatalf("GetChirpByID failed: %v", err)
	}

	if chirp.ID != chirpID {
		t.Errorf("expected ID %v, got %v", chirpID, chirp.ID)
	}

	if chirp.Body != body {
		t.Errorf("expected body %q, got %q", body, chirp.Body)
	}

	if chirp.UserID != userID {
		t.Errorf("expected userID %v, got %v", userID, chirp.UserID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetChirpByIDNotFound verifies handling when chirp is not found
func TestGetChirpByIDNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	chirpID := uuid.New()

	mock.ExpectQuery("SELECT id, created_at, updated_at, body, user_id FROM chirps").
		WithArgs(chirpID).
		WillReturnError(sql.ErrNoRows)

	queries := New(db)
	_, err = queries.GetChirpByID(context.Background(), chirpID)

	if err == nil {
		t.Error("expected error for non-existent chirp")
	}

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetChirpByIDQueryStructure verifies the parameter passed to database
func TestGetChirpByIDQueryStructure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	chirpID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(chirpID, time.Now(), time.Now(), "body", uuid.New())

	mock.ExpectQuery("SELECT id, created_at, updated_at, body, user_id FROM chirps").
		WithArgs(chirpID).
		WillReturnRows(rows)

	queries := New(db)
	queries.GetChirpByID(context.Background(), chirpID)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestChirpModelFields verifies Chirp struct has expected fields
func TestChirpModelFields(t *testing.T) {
	chirp := Chirp{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Body:      "Test chirp",
		UserID:    uuid.New(),
	}

	if chirp.ID == uuid.Nil {
		t.Error("expected non-nil ID")
	}

	if chirp.Body == "" {
		t.Error("expected non-empty Body")
	}

	if chirp.UserID == uuid.Nil {
		t.Error("expected non-nil UserID")
	}

	if chirp.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}

	if chirp.UpdatedAt.IsZero() {
		t.Error("expected non-zero UpdatedAt")
	}
}
