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

// TestNew verifies that New creates a Queries instance
func TestNew(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	queries := New(db)

	if queries == nil {
		t.Error("expected non-nil Queries")
	}

	if queries.db != db {
		t.Error("expected Queries.db to be the passed database")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestWithTx verifies that WithTx returns a new Queries with a transaction
func TestWithTx(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()

	queries := New(db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin failed: %v", err)
	}

	queriesWithTx := queries.WithTx(tx)

	if queriesWithTx == nil {
		t.Error("expected non-nil Queries from WithTx")
	}

	if queriesWithTx == queries {
		t.Error("WithTx should return a new Queries instance")
	}

	if queriesWithTx.db != tx {
		t.Error("expected Queries.db to be the passed transaction")
	}

	// Clean up
	tx.Rollback()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestCreateUserSuccess verifies successful user creation
func TestCreateUserSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	email := "test@example.com"
	hashedPassword := "hashed_password_123"
	userID := uuid.New()
	now := time.Now().UTC()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, email, hashedPassword, false)

	mock.ExpectQuery("INSERT INTO users").
		WithArgs(email, hashedPassword).
		WillReturnRows(rows)

	queries := New(db)
	user, err := queries.CreateUser(context.Background(), CreateUserParams{
		Email:          email,
		HashedPassword: hashedPassword,
	})

	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if user.Email != email {
		t.Errorf("expected email %q, got %q", email, user.Email)
	}

	if user.HashedPassword != hashedPassword {
		t.Errorf("expected hashed password %q, got %q", hashedPassword, user.HashedPassword)
	}

	if user.ID == uuid.Nil {
		t.Error("expected non-nil ID")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetUserByEmailSuccess verifies successful user retrieval by email
func TestGetUserByEmailSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	email := "test@example.com"
	userID := uuid.New()
	now := time.Now().UTC()
	hashedPassword := "hashed_pwd"

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, email, hashedPassword, false)

	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(email).
		WillReturnRows(rows)

	queries := New(db)
	user, err := queries.GetUserByEmail(context.Background(), email)

	if err != nil {
		t.Fatalf("GetUserByEmail failed: %v", err)
	}

	if user.Email != email {
		t.Errorf("expected email %q, got %q", email, user.Email)
	}

	if user.ID != userID {
		t.Errorf("expected ID %v, got %v", userID, user.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetUserByEmailNotFound verifies handling when user is not found
func TestGetUserByEmailNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	email := "nonexistent@example.com"

	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(email).
		WillReturnError(sql.ErrNoRows)

	queries := New(db)
	_, err = queries.GetUserByEmail(context.Background(), email)

	if err == nil {
		t.Error("expected error for non-existent user")
	}

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestDeleteAllUsersSuccess verifies successful deletion of all users
func TestDeleteAllUsersSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	expectedRowsAffected := int64(5)

	mock.ExpectExec("DELETE FROM users").
		WillReturnResult(sqlmock.NewResult(0, expectedRowsAffected))

	queries := New(db)
	rowsAffected, err := queries.DeleteAllUsers(context.Background())

	if err != nil {
		t.Fatalf("DeleteAllUsers failed: %v", err)
	}

	if rowsAffected != expectedRowsAffected {
		t.Errorf("expected %d rows affected, got %d", expectedRowsAffected, rowsAffected)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestDeleteAllUsersNoUsers verifies deletion when there are no users
func TestDeleteAllUsersNoUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM users").
		WillReturnResult(sqlmock.NewResult(0, 0))

	queries := New(db)
	rowsAffected, err := queries.DeleteAllUsers(context.Background())

	if err != nil {
		t.Fatalf("DeleteAllUsers failed: %v", err)
	}

	if rowsAffected != 0 {
		t.Errorf("expected 0 rows affected, got %d", rowsAffected)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestDeleteAllUsersDBError verifies error handling during deletion
func TestDeleteAllUsersDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	expectedErr := errors.New("database connection error")

	mock.ExpectExec("DELETE FROM users").
		WillReturnError(expectedErr)

	queries := New(db)
	_, err = queries.DeleteAllUsers(context.Background())

	if err == nil {
		t.Error("expected error during delete")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestUserModelFields verifies User struct has expected fields
func TestUserModelFields(t *testing.T) {
	user := User{
		ID:             uuid.New(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Email:          "test@example.com",
		HashedPassword: "hash123",
		IsChirpyRed:    false,
	}

	if user.ID == uuid.Nil {
		t.Error("expected non-nil ID")
	}

	if user.Email == "" {
		t.Error("expected non-empty Email")
	}

	if user.HashedPassword == "" {
		t.Error("expected non-empty HashedPassword")
	}

	if user.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}

	if user.UpdatedAt.IsZero() {
		t.Error("expected non-zero UpdatedAt")
	}
}

// TestCreateRefreshTokenSuccess verifies successful refresh token creation
func TestCreateRefreshTokenSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	token := "test-refresh-token-abc123"
	userID := uuid.New()
	expiresAt := time.Now().Add(60 * 24 * time.Hour)
	now := time.Now().UTC()

	rows := sqlmock.NewRows([]string{"token", "user_id", "created_at", "updated_at", "expires_at", "revoked_at"}).
		AddRow(token, userID, now, now, expiresAt, nil)

	mock.ExpectQuery("INSERT INTO refresh_tokens").
		WithArgs(token, userID, sqlmock.AnyArg()).
		WillReturnRows(rows)

	queries := New(db)
	refreshToken, err := queries.CreateRefreshToken(context.Background(), CreateRefreshTokenParams{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	})

	if err != nil {
		t.Fatalf("CreateRefreshToken failed: %v", err)
	}

	if refreshToken.Token != token {
		t.Errorf("expected token %q, got %q", token, refreshToken.Token)
	}

	if refreshToken.UserID != userID {
		t.Errorf("expected userID %v, got %v", userID, refreshToken.UserID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetRefreshTokenByTokenSuccess verifies successful refresh token retrieval
func TestGetRefreshTokenByTokenSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	token := "test-refresh-token"
	userID := uuid.New()
	now := time.Now().UTC()
	expiresAt := now.Add(60 * 24 * time.Hour)

	rows := sqlmock.NewRows([]string{"token", "user_id", "created_at", "updated_at", "expires_at", "revoked_at"}).
		AddRow(token, userID, now, now, expiresAt, nil)

	mock.ExpectQuery("SELECT token, user_id, created_at, updated_at, expires_at, revoked_at FROM refresh_tokens").
		WithArgs(token).
		WillReturnRows(rows)

	queries := New(db)
	refreshToken, err := queries.GetRefreshTokenByToken(context.Background(), token)

	if err != nil {
		t.Fatalf("GetRefreshTokenByToken failed: %v", err)
	}

	if refreshToken.Token != token {
		t.Errorf("expected token %q, got %q", token, refreshToken.Token)
	}

	if refreshToken.UserID != userID {
		t.Errorf("expected userID %v, got %v", userID, refreshToken.UserID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGetRefreshTokenByTokenNotFound verifies error when token not found
func TestGetRefreshTokenByTokenNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	token := "non-existent-token"

	mock.ExpectQuery("SELECT token, user_id, created_at, updated_at, expires_at, revoked_at FROM refresh_tokens").
		WithArgs(token).
		WillReturnError(sql.ErrNoRows)

	queries := New(db)
	_, err = queries.GetRefreshTokenByToken(context.Background(), token)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestRevokeRefreshTokenSuccess verifies successful token revocation
func TestRevokeRefreshTokenSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	token := "test-refresh-token"

	mock.ExpectExec("UPDATE refresh_tokens").
		WithArgs(token).
		WillReturnResult(sqlmock.NewResult(0, 1))

	queries := New(db)
	err = queries.RevokeRefreshToken(context.Background(), token)

	if err != nil {
		t.Fatalf("RevokeRefreshToken failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestRevokeRefreshTokenDBError verifies error handling during revocation
func TestRevokeRefreshTokenDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	token := "test-refresh-token"
	expectedErr := errors.New("database error")

	mock.ExpectExec("UPDATE refresh_tokens").
		WithArgs(token).
		WillReturnError(expectedErr)

	queries := New(db)
	err = queries.RevokeRefreshToken(context.Background(), token)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
