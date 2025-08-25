package middleware

import (
	"context"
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
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		
		firebaseUserID, email, err := am.validateFirebaseToken(token)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Get or create the user in our database
		user, err := am.userService.GetOrCreateUser(firebaseUserID, email)
		if err != nil {
			http.Error(w, "Failed to get or create user", http.StatusInternalServerError)
			return
		}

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