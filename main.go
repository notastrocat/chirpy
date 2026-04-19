package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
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
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	
	// Load the thread-safe value and format it into a string
	s := fmt.Sprintf("Hits: %d", cfg.fileServerHits.Load())
	w.Write([]byte(s))
}

// 3. Terminal Handler: Resets the metrics to zero
func (cfg *apiConfig) handlerResetMetrics(w http.ResponseWriter, r *http.Request) {
	cfg.fileServerHits.Store(0) // Safely reset to 0
	
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}

func main() {
	apiCfg := apiConfig{}
	mux := http.NewServeMux()

	// --- App Routing ---

	// Create the base file server handler
	fileServerHandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

	// Wrap it with the middleware and assign to /app/
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileServerHandler))

	mux.Handle("/app/assets/", http.StripPrefix("/app/assets/", http.FileServer(http.Dir("./assets"))))

	// --- API Routing ---

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Notice we use HandleFunc here because these are now standard handlers, not middlewares
	mux.HandleFunc("/metrics", apiCfg.handlerGetMetrics)
	mux.HandleFunc("/reset", apiCfg.handlerResetMetrics)

	s := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	s.ListenAndServe()
}

