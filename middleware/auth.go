package middleware

import (
	"context"
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/store"
)

type contextKey string

const UserIDKey contextKey = "user_id"


type AuthMiddleware struct {
	config     *config.Config
	userStore  *store.UserStore
	authClient *auth.Client
}

func NewAuthMiddleware(cfg *config.Config, userStore *store.UserStore, authClient *auth.Client) *AuthMiddleware {
	return &AuthMiddleware{
		config:     cfg,
		userStore:  userStore,
		authClient: authClient,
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
		
		firebaseUserID, err := am.validateFirebaseToken(token)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Get the user from our database using Firebase ID
		user, err := am.userStore.GetUserByFirebaseID(firebaseUserID)
		if err != nil {
			http.Error(w, "Failed to get user", http.StatusInternalServerError)
			return
		}
		
		if user == nil {
			http.Error(w, "User not found", http.StatusUnauthorized)
			return
		}

		// Store our database user ID in context
		ctx := context.WithValue(r.Context(), UserIDKey, user.ID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (am *AuthMiddleware) validateFirebaseToken(token string) (string, error) {
	ctx := context.Background()
	
	// Verify the Firebase ID token
	decodedToken, err := am.authClient.VerifyIDToken(ctx, token)
	if err != nil {
		return "", err
	}
	
	return decodedToken.UID, nil
}

func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}