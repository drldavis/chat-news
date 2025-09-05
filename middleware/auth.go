package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/service"
)

type contextKey string

const UserIDKey contextKey = "user_id"

const TestUserID = "0ca69a6f-6ee4-483d-8aaa-d8da89e1f1e3" // Fixed user ID for local testing

type AuthMiddleware struct {
	config      *config.Config
	authClient  *auth.Client
	userService *service.UserService
}

func NewAuthMiddleware(cfg *config.Config, authClient *auth.Client, userService *service.UserService) *AuthMiddleware {
	return &AuthMiddleware{
		config:      cfg,
		authClient:  authClient,
		userService: userService,
	}
}

func (am *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Local development bypass for testing
		if am.config.Local {
			slog.Info("Local mode: bypassing authentication",
				"method", r.Method,
				"path", r.URL.Path)
			ctx := context.WithValue(r.Context(), UserIDKey, TestUserID)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			slog.Warn("Missing authorization header",
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr)
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			slog.Warn("Invalid authorization header format",
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
				"auth_header_prefix", authHeader[:min(len(authHeader), 20)])
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		firebaseUserID, email, err := am.validateFirebaseToken(token)
		if err != nil {
			slog.Warn("Firebase token validation failed",
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
				"error", err)
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Get or create the user in our database
		user, err := am.userService.GetOrCreateUser(firebaseUserID, email)
		if err != nil {
			slog.Error("Failed to get or create user",
				"firebase_user_id", firebaseUserID,
				"email", email,
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
				"error", err)
			http.Error(w, "Failed to get or create user", http.StatusInternalServerError)
			return
		}

		// Log successful authentication
		slog.Info("User authenticated successfully",
			"user_id", user.ID,
			"firebase_user_id", firebaseUserID,
			"email", email,
			"method", r.Method,
			"path", r.URL.Path)

		// Store our database user ID in context
		ctx := context.WithValue(r.Context(), UserIDKey, user.ID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (am *AuthMiddleware) validateFirebaseToken(token string) (string, string, error) {
	ctx := context.Background()

	// Verify the Firebase ID token
	decodedToken, err := am.authClient.VerifyIDToken(ctx, token)
	if err != nil {
		return "", "", err
	}

	// Extract email from Firebase token claims
	email, ok := decodedToken.Claims["email"].(string)
	if !ok {
		email = "" // Email might not always be available
	}

	return decodedToken.UID, email, nil
}

func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}
