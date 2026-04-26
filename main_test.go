package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"chirpy/internal/auth"
	"chirpy/internal/database"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// TestApiConfigMiddlewareMetricsInc tests the metrics middleware increment
func TestApiConfigMiddlewareMetricsInc(t *testing.T) {
	cfg := &apiConfig{
		platform: "dev",
	}

	// Create a simple test handler that writes OK
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	middleware := cfg.middlewareMetricsInc(nextHandler)

	// Create a test request
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Call the middleware
	middleware.ServeHTTP(w, req)

	// Verify the handler was called
	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	// Verify the metrics counter was incremented
	if cfg.fileServerHits.Load() != 1 {
		t.Errorf("expected hits to be 1, got %d", cfg.fileServerHits.Load())
	}
}

// TestApiConfigMiddlewareMetricsIncMultipleCalls tests multiple increments
func TestApiConfigMiddlewareMetricsIncMultipleCalls(t *testing.T) {
	cfg := &apiConfig{
		platform: "dev",
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := cfg.middlewareMetricsInc(nextHandler)

	// Call the middleware multiple times
	for i := 1; i <= 5; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, req)

		if cfg.fileServerHits.Load() != int32(i) {
			t.Errorf("iteration %d: expected hits to be %d, got %d", i, i, cfg.fileServerHits.Load())
		}
	}
}

// TestApiConfigHandlerGetMetrics tests the metrics handler
func TestApiConfigHandlerGetMetrics(t *testing.T) {
	cfg := &apiConfig{
		platform: "dev",
	}
	cfg.fileServerHits.Store(42)

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	cfg.handlerGetMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	if ct := w.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("expected Content-Type text/html, got %s", ct)
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("42")) {
		t.Error("expected metrics output to contain visit count")
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("Chirpy")) {
		t.Error("expected metrics output to contain 'Chirpy'")
	}
}

// TestApiConfigHandlerGetMetricsZero tests metrics with zero hits
func TestApiConfigHandlerGetMetricsZero(t *testing.T) {
	cfg := &apiConfig{
		platform: "dev",
	}
	cfg.fileServerHits.Store(0)

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	cfg.handlerGetMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("0")) {
		t.Error("expected metrics output to contain 0")
	}
}

// TestApiConfigHandlerResetNotDev tests reset handler in non-dev environment
func TestApiConfigHandlerResetNotDev(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform: "prod",
		db:       queries,
	}
	cfg.fileServerHits.Store(100)

	req := httptest.NewRequest("POST", "/admin/reset", nil)
	w := httptest.NewRecorder()

	cfg.handlerReset(w, req)

	// Should return 403 Forbidden
	if w.Code != http.StatusForbidden {
		t.Errorf("expected status Forbidden, got %d", w.Code)
	}

	// Hits should not be reset
	if cfg.fileServerHits.Load() != 100 {
		t.Error("metrics should not be reset in non-dev environment")
	}

	if ct := w.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("expected Content-Type text/plain, got %s", ct)
	}
}

// TestApiConfigHandlerResetDev tests reset handler in dev environment
func TestApiConfigHandlerResetDev(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	mock.ExpectExec("DELETE FROM users").
		WillReturnResult(sqlmock.NewResult(0, 0))

	queries := database.New(db)
	cfg := &apiConfig{
		platform: "dev",
		db:       queries,
	}
	cfg.fileServerHits.Store(100)

	req := httptest.NewRequest("POST", "/admin/reset", nil)
	w := httptest.NewRecorder()

	cfg.handlerReset(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	// Hits should be reset
	if cfg.fileServerHits.Load() != 0 {
		t.Error("metrics should be reset in dev environment")
	}

	if ct := w.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("expected Content-Type text/plain, got %s", ct)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestApiConfigHandleValidationTooLong tests chirp validation with too long body
func TestApiConfigHandleValidationTooLong(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	tokenSecret := "test-secret-key"
	userID := uuid.New()
	now := time.Now().UTC()

	// Mock GetUserByID
	userRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, "test@example.com", "hashed_pwd", false)
	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(userID).
		WillReturnRows(userRows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: tokenSecret,
	}

	// Create a valid JWT token
	token, _ := auth.MakeJWT(userID, tokenSecret, 1*time.Hour)

	// Create a chirp body longer than 140 characters
	longBody := ""
	for i := 0; i < 141; i++ {
		longBody += "a"
	}

	reqBody := map[string]interface{}{
		"body": longBody,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/chirps", bytes.NewReader(body))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	w := httptest.NewRecorder()

	cfg.handleValidation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status BadRequest, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] != "Chirp is too long" {
		t.Errorf("expected error message 'Chirp is too long', got %s", response["error"])
	}
}

// TestApiConfigHandleValidationBadWords tests chirp validation with bad words
func TestApiConfigHandleValidationBadWords(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	tokenSecret := "test-secret-key"
	userID := uuid.New()
	chirpID := uuid.New()
	now := time.Now().UTC()

	// Mock GetUserByID
	userRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, "test@example.com", "hashed_pwd", false)
	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(userID).
		WillReturnRows(userRows)

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
		AddRow(chirpID, now, now, "This is a **** chirp", userID)

	mock.ExpectQuery("INSERT INTO chirps").
		WithArgs("This is a **** chirp", userID).
		WillReturnRows(rows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: tokenSecret,
	}

	// Create a valid JWT token
	token, _ := auth.MakeJWT(userID, tokenSecret, 1*time.Hour)

	reqBody := map[string]interface{}{
		"body": "This is a kerfuffle chirp",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/chirps", bytes.NewReader(body))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	w := httptest.NewRecorder()

	cfg.handleValidation(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status Created, got %d", w.Code)
	}

	var response Chirp
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Body != "This is a **** chirp" {
		t.Errorf("expected body to have censored word, got %s", response.Body)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestApiConfigHandleValidationAllBadWords tests censoring multiple bad words
func TestApiConfigHandleValidationAllBadWords(t *testing.T) {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}

	for _, badWord := range badWords {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		tokenSecret := "test-secret-key"
		userID := uuid.New()
		chirpID := uuid.New()
		now := time.Now().UTC()

		// Mock GetUserByID
		userRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
			AddRow(userID, now, now, "test@example.com", "hashed_pwd", false)
		mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
			WithArgs(userID).
			WillReturnRows(userRows)

		rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "body", "user_id"}).
			AddRow(chirpID, now, now, "This is a **** word", userID)

		mock.ExpectQuery("INSERT INTO chirps").
			WillReturnRows(rows)

		queries := database.New(db)
		cfg := &apiConfig{
			platform:  "dev",
			db:        queries,
			jwtSecret: tokenSecret,
		}

		// Create a valid JWT token
		token, _ := auth.MakeJWT(userID, tokenSecret, 1*time.Hour)

		reqBody := map[string]interface{}{
			"body": "This is a " + badWord + " word",
		}

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/chirps", bytes.NewReader(body))
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
		w := httptest.NewRecorder()

		cfg.handleValidation(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("word %q: expected status Created, got %d", badWord, w.Code)
		}

		var response Chirp
		json.Unmarshal(w.Body.Bytes(), &response)

		if response.Body != "This is a **** word" {
			t.Errorf("word %q: expected censored, got %s", badWord, response.Body)
		}
	}
}

// TestApiConfigHandleValidationInvalidJSON tests validation with invalid JSON
func TestApiConfigHandleValidationInvalidJSON(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	tokenSecret := "test-secret-key"
	userID := uuid.New()
	now := time.Now().UTC()

	// Mock GetUserByID
	userRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, "test@example.com", "hashed_pwd", false)
	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(userID).
		WillReturnRows(userRows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: tokenSecret,
	}

	// Create a valid JWT token
	token, _ := auth.MakeJWT(userID, tokenSecret, 1*time.Hour)

	req := httptest.NewRequest("POST", "/api/chirps", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	w := httptest.NewRecorder()

	cfg.handleValidation(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status InternalServerError, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] != "Something went wrong" {
		t.Errorf("expected error 'Something went wrong', got %s", response["error"])
	}
}

// TestApiConfigHandlerGetChirpByIDInvalidID tests get chirp with invalid ID
func TestApiConfigHandlerGetChirpByIDInvalidID(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform: "dev",
		db:       queries,
	}

	// Use a mux to handle path parameters like the real server does
	mux := http.NewServeMux()
	req := httptest.NewRequest("GET", "/api/chirps/invalid-uuid", nil)
	w := httptest.NewRecorder()

	// Manually extract the ID like the handler would
	req.SetPathValue("id", "invalid-uuid")
	cfg.handleGetChirpByID(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status BadRequest, got %d", w.Code)
	}

	_ = mux
}

// TestApiConfigHandleUserCreationInvalidJSON tests user creation with invalid JSON
func TestApiConfigHandleUserCreationInvalidJSON(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform: "dev",
		db:       queries,
	}

	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	cfg.handleUserCreation(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status InternalServerError, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] != "Something went wrong" {
		t.Errorf("expected error 'Something went wrong', got %s", response["error"])
	}
}

// TestChirpStructMarshaling tests Chirp struct JSON marshaling
func TestChirpStructMarshaling(t *testing.T) {
	chirpID := uuid.New()
	userID := uuid.New()
	now := time.Now()

	chirp := Chirp{
		ID:        chirpID,
		CreatedAt: now,
		UpdatedAt: now,
		Body:      "Test chirp",
		UserID:    userID,
	}

	data, err := json.Marshal(chirp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var unmarshaled Chirp
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if unmarshaled.ID != chirpID {
		t.Errorf("expected ID %v, got %v", chirpID, unmarshaled.ID)
	}

	if unmarshaled.Body != "Test chirp" {
		t.Errorf("expected Body 'Test chirp', got %s", unmarshaled.Body)
	}

	if unmarshaled.UserID != userID {
		t.Errorf("expected UserID %v, got %v", userID, unmarshaled.UserID)
	}
}

// TestUserStructMarshaling tests User struct JSON marshaling
func TestUserStructMarshaling(t *testing.T) {
	userID := uuid.New()
	now := time.Now()
	jwtToken := "test.jwt.token"
	refreshToken := "test-refresh-token"

	user := User{
		ID:           userID,
		CreatedAt:    now,
		UpdatedAt:    now,
		Email:        "test@example.com",
		Token:        jwtToken,
		RefreshToken: refreshToken,
	}

	data, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var unmarshaled User
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if unmarshaled.ID != userID {
		t.Errorf("expected ID %v, got %v", userID, unmarshaled.ID)
	}

	if unmarshaled.Email != "test@example.com" {
		t.Errorf("expected Email 'test@example.com', got %s", unmarshaled.Email)
	}

	if unmarshaled.Token != jwtToken {
		t.Errorf("expected Token %q, got %q", jwtToken, unmarshaled.Token)
	}

	if unmarshaled.RefreshToken != refreshToken {
		t.Errorf("expected RefreshToken %q, got %q", refreshToken, unmarshaled.RefreshToken)
	}
}

// TestApiConfigStruct tests apiConfig struct fields
func TestApiConfigStruct(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform: "dev",
		db:       queries,
	}

	if cfg.platform != "dev" {
		t.Errorf("expected platform 'dev', got %s", cfg.platform)
	}

	if cfg.db != queries {
		t.Error("expected db to be set")
	}

	if cfg.fileServerHits.Load() != 0 {
		t.Errorf("expected initial fileServerHits to be 0, got %d", cfg.fileServerHits.Load())
	}

	db.Close()
}

// TestHandleUserLoginSuccess tests successful user login with JWT and refresh token
func TestHandleUserLoginSuccess(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	email := "test@example.com"
	password := "password123"
	userID := uuid.New()
	jwtSecret := "test-secret"
	hashedPassword, _ := auth.HashPassword(password)
	now := time.Now().UTC()

	// Mock GetUserByEmail
	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, email, hashedPassword, false)
	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(email).
		WillReturnRows(rows)

	// Mock CreateRefreshToken - accept any arguments since refresh token is randomly generated
	// Return a mock refresh token with any value
	mockRefreshToken := "mock-refresh-token-value"
	mockExpiresAt := now.Add(60 * 24 * time.Hour)
	tokenRows := sqlmock.NewRows([]string{"token", "user_id", "created_at", "updated_at", "expires_at", "revoked_at"}).
		AddRow(mockRefreshToken, userID, now, now, mockExpiresAt, nil)
	mock.ExpectQuery("INSERT INTO refresh_tokens").
		WithArgs(sqlmock.AnyArg(), userID, sqlmock.AnyArg()).
		WillReturnRows(tokenRows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: jwtSecret,
	}

	reqBody := map[string]interface{}{
		"email":    email,
		"password": password,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	cfg.handleUserLogin(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	var response User
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Email != email {
		t.Errorf("expected email %q, got %q", email, response.Email)
	}

	if response.Token == "" {
		t.Error("expected non-empty JWT token")
	}

	if response.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
}

// TestHandleUserLoginInvalidPassword tests login with wrong password
func TestHandleUserLoginInvalidPassword(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	email := "test@example.com"
	password := "password123"
	wrongPassword := "wrongpassword"
	userID := uuid.New()
	jwtSecret := "test-secret"
	hashedPassword, _ := auth.HashPassword(password)
	now := time.Now().UTC()

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "email", "hashed_password", "is_chirpy_red"}).
		AddRow(userID, now, now, email, hashedPassword, false)
	mock.ExpectQuery("SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users").
		WithArgs(email).
		WillReturnRows(rows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: jwtSecret,
	}

	reqBody := map[string]interface{}{
		"email":    email,
		"password": wrongPassword,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	cfg.handleUserLogin(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status Unauthorized, got %d", w.Code)
	}
}

// TestHandleRefreshSuccess tests successful token refresh
func TestHandleRefreshSuccess(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	jwtSecret := "test-secret"
	userID := uuid.New()
	refreshToken := auth.MakeRefreshToken()
	now := time.Now().UTC()
	expiresAt := now.Add(60 * 24 * time.Hour)

	// Mock GetRefreshTokenByToken
	rows := sqlmock.NewRows([]string{"token", "user_id", "created_at", "updated_at", "expires_at", "revoked_at"}).
		AddRow(refreshToken, userID, now, now, expiresAt, nil)
	mock.ExpectQuery("SELECT token, user_id, created_at, updated_at, expires_at, revoked_at FROM refresh_tokens").
		WithArgs(refreshToken).
		WillReturnRows(rows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: jwtSecret,
	}

	req := httptest.NewRequest("POST", "/api/refresh", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", refreshToken))
	w := httptest.NewRecorder()

	cfg.handleRefresh(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["token"] == "" {
		t.Error("expected non-empty JWT token")
	}
}

// TestHandleRefreshExpiredToken tests refresh with expired token
func TestHandleRefreshExpiredToken(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	jwtSecret := "test-secret"
	userID := uuid.New()
	refreshToken := auth.MakeRefreshToken()
	now := time.Now().UTC()

	// Mock GetRefreshTokenByToken with expired token
	rows := sqlmock.NewRows([]string{"token", "user_id", "created_at", "updated_at", "expires_at", "revoked_at"}).
		AddRow(refreshToken, userID, now, now, time.Now().Add(-1*time.Hour), nil)
	mock.ExpectQuery("SELECT").
		WithArgs(refreshToken).
		WillReturnRows(rows)

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: jwtSecret,
	}

	req := httptest.NewRequest("POST", "/api/refresh", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", refreshToken))
	w := httptest.NewRecorder()

	cfg.handleRefresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status Unauthorized, got %d", w.Code)
	}
}

// TestHandleRefreshMissingAuthHeader tests refresh without authorization header
func TestHandleRefreshMissingAuthHeader(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: "test-secret",
	}

	req := httptest.NewRequest("POST", "/api/refresh", nil)
	w := httptest.NewRecorder()

	cfg.handleRefresh(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status Unauthorized, got %d", w.Code)
	}
}

// TestHandleRevocationSuccess tests successful token revocation
func TestHandleRevocationSuccess(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	refreshToken := auth.MakeRefreshToken()

	mock.ExpectExec("UPDATE refresh_tokens").
		WithArgs(refreshToken).
		WillReturnResult(sqlmock.NewResult(0, 1))

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: "test-secret",
	}

	req := httptest.NewRequest("POST", "/api/revoke", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", refreshToken))
	w := httptest.NewRecorder()

	cfg.handleRevocation(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status NoContent, got %d", w.Code)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestHandleRevocationMissingAuthHeader tests revocation without authorization header
func TestHandleRevocationMissingAuthHeader(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform:  "dev",
		db:        queries,
		jwtSecret: "test-secret",
	}

	req := httptest.NewRequest("POST", "/api/revoke", nil)
	w := httptest.NewRecorder()

	cfg.handleRevocation(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status Unauthorized, got %d", w.Code)
	}
}

// TestContextCancellation tests that handlers handle request context
func TestContextCancellation(t *testing.T) {
	db, _, _ := sqlmock.New()
	defer db.Close()

	queries := database.New(db)
	cfg := &apiConfig{
		platform: "dev",
		db:       queries,
	}

	// Create a cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest("GET", "/metrics", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	// This should not panic
	cfg.handlerGetMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK even with cancelled context, got %d", w.Code)
	}
}
