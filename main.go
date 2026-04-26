package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"database/sql"

	"chirpy/internal/auth"
	"chirpy/internal/database"
)

type apiConfig struct {
	fileServerHits atomic.Int32
	platform       string
	db             *database.Queries
	jwtSecret      string
	polkaKey	   string
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileServerHits.Add(1) // explicitly add 1
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handlerGetMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	// Load the thread-safe value and format it into a string
	s := fmt.Sprintf(`
    <html>
        <body>
             <h1>Welcome, Chirpy Admin</h1>
            <p>Chirpy has been visited %d times!</p>
        </body>
    </html>
    `, cfg.fileServerHits.Load())
	w.Write([]byte(s))
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden"))
		return
	}

	cfg.fileServerHits.Store(0) // Safely reset to 0

	numDeleted, err := cfg.db.DeleteAllUsers(r.Context())
	if err != nil {
		log.Printf("Error deleting all users: %v", err)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, "Successfully reset metrics and deleted %d users", numDeleted)
}

func (cfg *apiConfig) handleValidation(w http.ResponseWriter, r *http.Request) {
	type reqParameters struct {
		Body string `json:"body"`
		// UserID uuid.UUID `json:"user_id"`
	}

	type resParameters struct {
		// CleanedBody string `json:"cleaned_body,omitempty"`
		Error string `json:"error,omitempty"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Println(err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	userUUID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		log.Println(err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Verify user exists before creating chirp
	_, err = cfg.db.GetUserByID(r.Context(), userUUID)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("User not found: %s", userUUID)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		log.Printf("Error getting user by ID: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := reqParameters{}
	err = decoder.Decode(&reqParams)
	if err != nil {
		log.Printf("Error decoding reqParams: %v", err)
		resParams := resParameters{
			Error: "Something went wrong",
		}

		dat, marshalErr := json.Marshal(resParams)
		if marshalErr != nil {
			log.Printf("Error marshaling JSON: %v", marshalErr)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(dat)
		return
	}

	if len(reqParams.Body) > 140 {
		log.Printf("chirp is too long: %d", len(reqParams.Body))

		resParams := resParameters{
			Error: "Chirp is too long",
		}

		dat, marshalErr := json.Marshal(resParams)
		if marshalErr != nil {
			log.Printf("Error marshaling JSON: %v", marshalErr)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(dat)
		return
	}

	badWords := map[string]bool{
		"kerfuffle": true,
		"sharbert":  true,
		"fornax":    true,
	}

	words := strings.Split(reqParams.Body, " ")

	for i, word := range words {
		lowerWord := strings.ToLower(word)

		if badWords[lowerWord] {
			words[i] = "****"
		}
	}

	cleanedChirp := strings.Join(words, " ")

	createdChirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanedChirp,
		UserID: userUUID,
	})
	if err != nil {
		log.Printf("Error creating chirp: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	jsonChirp := Chirp{
		ID:        createdChirp.ID,
		CreatedAt: createdChirp.CreatedAt,
		UpdatedAt: createdChirp.UpdatedAt,
		Body:      createdChirp.Body,
		UserID:    createdChirp.UserID,
	}

	dat, marshalErr := json.Marshal(jsonChirp)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(dat)
}

func (cfg *apiConfig) handleUserCreation(w http.ResponseWriter, r *http.Request) {
	type reqParameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type resParameters struct {
		Error string `json:"error,omitempty"`
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := reqParameters{}
	err := decoder.Decode(&reqParams)
	if err != nil {
		log.Printf("Error decoding reqParams: %v", err)
		resParams := resParameters{
			Error: "Something went wrong",
		}

		dat, marshalErr := json.Marshal(resParams)
		if marshalErr != nil {
			log.Printf("Error marshaling JSON: %v", marshalErr)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(dat)
		return
	}

	hashedPassword, err := auth.HashPassword(reqParams.Password)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          reqParams.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		log.Printf("Error creating user: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	createdUser := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}

	dat, marshalErr := json.Marshal(createdUser)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(dat)
}

func (cfg *apiConfig) handleGetChirps(w http.ResponseWriter, r *http.Request) {
	var chirps []database.Chirp
	var err error

	authorID := r.URL.Query().Get("author_id")
	if authorID != "" {
		chirps, err = cfg.db.GetAllChirpsForUser(r.Context(), uuid.MustParse(authorID))
		if err != nil {
			log.Printf("Error getting chirps: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	} else {
		chirps, err = cfg.db.GetAllChirps(r.Context())
		if err != nil {
			log.Printf("Error getting chirps: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	sortOrder := r.URL.Query().Get("sort")
	if sortOrder == "desc" {
		slices.SortFunc(chirps, func(a, b database.Chirp) int {
			return b.CreatedAt.Compare(a.CreatedAt)
		})
	} else {
		slices.SortFunc(chirps, func(a, b database.Chirp) int {
			return a.CreatedAt.Compare(b.CreatedAt)
		})
	}

	var gotChirps []Chirp
	for _, chirp := range chirps {
		gotChirps = append(gotChirps, Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}

	dat, marshalErr := json.Marshal(gotChirps)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// fmt.Println(string(dat))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dat)
}

func (cfg *apiConfig) handleGetChirpByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Invalid chirp ID: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	chirp, err := cfg.db.GetChirpByID(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		log.Printf("Error getting chirp by ID: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	gotChirp := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	dat, marshalErr := json.Marshal(gotChirp)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dat)
}

func (cfg *apiConfig) handleUserLogin(w http.ResponseWriter, r *http.Request) {
	type reqParameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type resParameters struct {
		Error string `json:"error,omitempty"`
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := reqParameters{}
	err := decoder.Decode(&reqParams)
	if err != nil {
		log.Printf("Error decoding reqParams: %v", err)
		resParams := resParameters{
			Error: "Something went wrong",
		}

		dat, marshalErr := json.Marshal(resParams)
		if marshalErr != nil {
			log.Printf("Error marshaling JSON: %v", marshalErr)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(dat)
		return
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), reqParams.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("User not found: %s", reqParams.Email)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		log.Printf("Error getting user by email: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	issok, err := auth.CheckPasswordHash(reqParams.Password, user.HashedPassword)
	if err != nil {
		log.Printf("Error comparing password and hash: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if !issok {
		log.Printf("Invalid password for email: %s", reqParams.Email)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	gotUser := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}

	expiresIn := 3600 * time.Second // default to 1 hour

	createdJWT, err := auth.MakeJWT(gotUser.ID, cfg.jwtSecret, expiresIn)
	if err != nil {
		log.Printf("Error creating JWT: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	refreshToken := auth.MakeRefreshToken()

	gotUser.Token = createdJWT
	gotUser.RefreshToken = refreshToken

	createdRefreshToken, err := cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    gotUser.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour), // refresh token valid for 60 days
	})
	if err != nil {
		log.Printf("Error creating refresh token in DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Printf("Created refresh token: %s for user ID: %s", createdRefreshToken.Token, gotUser.ID)

	dat, marshalErr := json.Marshal(gotUser)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dat)
}

func (cfg *apiConfig) handleRefresh(w http.ResponseWriter, r *http.Request) {
	// check for authorization header only. it doesn't accept a body.

	curRefreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting refresh token: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	tokenData, err := cfg.db.GetRefreshTokenByToken(r.Context(), curRefreshToken)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("Refresh token not found in DB: %s", curRefreshToken)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		log.Printf("Error getting refresh token from DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// check if the token is expired
	if time.Now().After(tokenData.ExpiresAt) {
		log.Printf("Refresh token expired: %s", curRefreshToken)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// check if the token was revoked - using the revoked_at field. if it's not null, the token is revoked.
	if tokenData.RevokedAt.Valid {
		log.Printf("Refresh token revoked at %v: %s", tokenData.RevokedAt.Time, curRefreshToken)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	userID := tokenData.UserID

	newJWT, err := auth.MakeJWT(userID, cfg.jwtSecret, 3600*time.Second)
	if err != nil {
		log.Printf("Error creating new JWT: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	type resParameters struct {
		Token string `json:"token"`
	}

	resParams := resParameters{
		Token: newJWT,
	}

	dat, marshalErr := json.Marshal(resParams)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dat)
}

func (cfg *apiConfig) handleRevocation(w http.ResponseWriter, r *http.Request) {
	curToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting refresh token for revocation: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	err = cfg.db.RevokeRefreshToken(r.Context(), curToken)
	if err != nil {
		log.Printf("Error revoking refresh token in DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	// req needs to have the access token, new email and new password. all fields are optional except the access token. if email or password is not provided, it won't be updated.

	type reqParameters struct {
		Email    *string `json:"email,omitempty"`
		Password *string `json:"password,omitempty"`
	}
	type resParameters struct {
		Error string `json:"error,omitempty"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting access token: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	userUUID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		log.Printf("Error validating JWT: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := reqParameters{}
	err = decoder.Decode(&reqParams)
	if err != nil {
		log.Printf("Error decoding reqParams: %v", err)
		resParams := resParameters{
			Error: "Something went wrong",
		}

		dat, marshalErr := json.Marshal(resParams)
		if marshalErr != nil {
			log.Printf("Error marshaling JSON: %v", marshalErr)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(dat)
		return
	}

	var email string
	var hashedPassword string

	if reqParams.Email != nil {
		email = *reqParams.Email
	}

	if reqParams.Password != nil {
		hashed, err := auth.HashPassword(*reqParams.Password)
		if err != nil {
			log.Printf("Error hashing new password: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		hashedPassword = hashed
	}

	updatedUser, err := cfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
		ID:             userUUID,
		Email:          email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		log.Printf("Error updating user in DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	jsonUser := User{
		ID:          updatedUser.ID,
		CreatedAt:   updatedUser.CreatedAt,
		UpdatedAt:   updatedUser.UpdatedAt,
		Email:       updatedUser.Email,
		IsChirpyRed: updatedUser.IsChirpyRed,
	}

	dat, marshalErr := json.Marshal(jsonUser)
	if marshalErr != nil {
		log.Printf("Error marshaling JSON: %v", marshalErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dat)
}

func (cfg *apiConfig) handleDeleteChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting access token: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		log.Printf("Error validating JWT: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	idStr := r.PathValue("chirpID")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Invalid chirp ID: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Verify chirp exists and belongs to the user
	chirp, err := cfg.db.GetChirpByID(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		log.Printf("Error getting chirp: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if chirp.UserID != userID {
		log.Printf("User %s attempted to delete chirp owned by %s", userID, chirp.UserID)
		w.WriteHeader(http.StatusForbidden)
		return
	}

	err = cfg.db.DeleteChirpByID(r.Context(), database.DeleteChirpByIDParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		log.Printf("Error deleting chirp: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) handleMembershipUpdate(w http.ResponseWriter, r *http.Request) {
	type reqParameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	reqPolkaKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		log.Printf("Error getting API key: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if reqPolkaKey != cfg.polkaKey {
		log.Printf("Invalid API key")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := reqParameters{}
	err = decoder.Decode(&reqParams)
	if err != nil {
		log.Printf("Error decoding reqParams: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if reqParams.Event != "user.upgraded" {
		log.Printf("Received unsupported event type: %s", reqParams.Event)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, err := uuid.Parse(reqParams.Data.UserID)
	if err != nil {
		log.Printf("Invalid user ID in webhook payload: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	_, err = cfg.db.GetUserByID(r.Context(), userID)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("User not found for ID in webhook payload: %s", userID)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		log.Printf("Error getting user by ID from webhook payload: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	err = cfg.db.UpdateMembershipByID(r.Context(), userID)
	if err != nil {
		log.Printf("Error updating user membership in DB: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	jwt := os.Getenv("JWT_SECRET")
	polkaSecret := os.Getenv("POLKA_KEY")

	// log.Printf("Attempting connection to DB: %s", dbURL)
	// log.Printf("Running on platform: %s", platform)

	db, dbErr := sql.Open("postgres", dbURL)
	if dbErr != nil {
		log.Printf("Error opening a connection to DB! %v", dbErr)
	}

	dbQueries := database.New(db)

	apiCfg := apiConfig{
		db:             dbQueries,
		fileServerHits: atomic.Int32{},
		platform:       platform,
		jwtSecret:      jwt,
		polkaKey:       polkaSecret,
	}

	mux := http.NewServeMux()

	// --- App Routing ---

	// Create the base file server handler
	fileServerHandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

	// Wrap it with the middleware and assign to /app/
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileServerHandler))

	mux.Handle("/app/assets", http.StripPrefix("/app/assets/", http.FileServer(http.Dir("./assets"))))

	// --- API Routing ---

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Notice we use HandleFunc here because these are now standard handlers, not middlewares
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerGetMetrics)

	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)

	mux.HandleFunc("POST /api/chirps", apiCfg.handleValidation)

	mux.HandleFunc("POST /api/users", apiCfg.handleUserCreation)

	mux.HandleFunc("POST /api/login", apiCfg.handleUserLogin)

	mux.HandleFunc("GET /api/chirps", apiCfg.handleGetChirps)

	mux.HandleFunc("GET /api/chirps/{id}", apiCfg.handleGetChirpByID)

	mux.HandleFunc("POST /api/refresh", apiCfg.handleRefresh)

	mux.HandleFunc("POST /api/revoke", apiCfg.handleRevocation)

	mux.HandleFunc("PUT /api/users", apiCfg.handleUpdateUser)

	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handleDeleteChirp)

	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handleMembershipUpdate)

	s := http.Server{
		Addr:    "0.0.0.0:8080",
		Handler: mux,
	}

	log.Fatal(s.ListenAndServe())
}
