package middleware

import "net/http"

// CORSMiddleware adds CORS headers to allow cross-origin requests from allowed origins
func CORSMiddleware(next http.Handler) http.Handler {
	// Define allowed origins
	allowedOrigins := []string{
		"http://localhost:3000",
		"http://localhost:3001", // Next.js dev server
		"https://dev.mychatnews.com",
		"https://mychatnews.com",
		"http://localhost:8080",
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		// Check if origin is allowed
		isAllowed := false
		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				isAllowed = true
				break
			}
		}

		// Set CORS headers only for allowed origins
		if isAllowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			if isAllowed {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusForbidden)
			}
			return
		}

		next.ServeHTTP(w, r)
	})
}
