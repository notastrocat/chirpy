package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"encoding/json"
	"log"
    "strings"
)

type apiConfig struct {
	fileServerHits atomic.Int32
}

// 1. The Middleware: Increments the counter, then passes to the next handler
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileServerHits.Add(1) // explicitly add 1
		next.ServeHTTP(w, r)
	})
}

// 2. Terminal Handler: Just returns the current metrics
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

// 3. Terminal Handler: Resets the metrics to zero
func (cfg *apiConfig) handlerResetMetrics(w http.ResponseWriter, r *http.Request) {
	cfg.fileServerHits.Store(0) // Safely reset to 0
	
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}

func handleValidation(w http.ResponseWriter, r *http.Request) {
    type reqParameters struct {
        Body string `json:"body"`
    }
    
    type resParameters struct {
        CleanedBody string `json:"cleaned_body,omitempty"`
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
	
	resParams := resParameters{
	    CleanedBody: cleanedChirp,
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

func main() {
	apiCfg := apiConfig{}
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
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerResetMetrics)
	
	mux.HandleFunc("POST /api/validate_chirp", handleValidation)

	s := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	s.ListenAndServe()
}

