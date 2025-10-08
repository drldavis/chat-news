package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/service"
)

type contextKey string

const UserIDKey contextKey = "user_id"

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

		user, err := am.userService.GetUserByFirebaseID(firebaseUserID)
		if err != nil {
			slog.Error("Failed to load user",
				"firebase_user_id", firebaseUserID,
				"email", email,
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
				"error", err)
			http.Error(w, "Failed to load user", http.StatusInternalServerError)
			return
		}

		if user == nil {
			if am.config != nil && am.config.DisableSignup {
				slog.Warn("User not found and signups disabled",
					"firebase_user_id", firebaseUserID,
					"email", email,
					"method", r.Method,
					"path", r.URL.Path,
					"remote_addr", r.RemoteAddr)
				http.Error(w, "User signup disabled", http.StatusForbidden)
				return
			}

			user, err = am.userService.CreateUser(firebaseUserID, email)
			if err != nil {
				if errors.Is(err, service.ErrSignupDisabled) {
					slog.Warn("User creation blocked by signup configuration",
						"firebase_user_id", firebaseUserID,
						"email", email,
						"method", r.Method,
						"path", r.URL.Path,
						"remote_addr", r.RemoteAddr)
					http.Error(w, "User signup disabled", http.StatusForbidden)
					return
				}

				slog.Error("Failed to create user",
					"firebase_user_id", firebaseUserID,
					"email", email,
					"method", r.Method,
					"path", r.URL.Path,
					"remote_addr", r.RemoteAddr,
					"error", err)
				http.Error(w, "Failed to create user", http.StatusInternalServerError)
				return
			}

			slog.Info("Created new user from Firebase token",
				"user_id", user.ID,
				"firebase_user_id", firebaseUserID,
				"email", email,
				"method", r.Method,
				"path", r.URL.Path)
		}

		slog.Info("User authenticated successfully",
			"user_id", user.ID,
			"firebase_user_id", firebaseUserID,
			"email", email,
			"method", r.Method,
			"path", r.URL.Path)

		ctx := context.WithValue(r.Context(), UserIDKey, user.ID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (am *AuthMiddleware) validateFirebaseToken(token string) (string, string, error) {
	ctx := context.Background()

	// Verify the Firebase ID token
	decodedToken, err := am.authClient.VerifyIDToken(ctx, token)
	if err != nil {
		return "", "", fmt.Errorf("failed to verify ID token: %w", err)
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
