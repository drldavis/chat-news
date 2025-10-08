package handler

import (
	"encoding/json"
	"net/http"

	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
	"github.com/drldavis/chat-news/types"
)

type AuthHandler struct {
	userService *service.UserService
	allowSignUp bool
}

func NewAuthHandler(userService *service.UserService, allowSignUp bool) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		allowSignUp: allowSignUp,
	}
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FirebaseToken string `json:"firebase_token"`
		Email         string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.SignIn(req.FirebaseToken, req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"message": "Sign in successful",
		"user":    user,
	})
}

func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	if !h.allowSignUp {
		http.Error(w, "Sign ups are disabled in this environment", http.StatusForbidden)
		return
	}

	var req struct {
		FirebaseToken string `json:"firebase_token"`
		Email         string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.SignUp(req.FirebaseToken, req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"message": "Sign up successful",
		"user":    user,
	})
}

func (h *AuthHandler) SignOut(w http.ResponseWriter, r *http.Request) {
	// Could get user ID from context if this becomes a protected route
	err := h.userService.SignOut("")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Sign out successful"})
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	// Return simple response with user ID (middleware already validated the user exists)
	response := map[string]any{
		"user_id": userID,
		"message": "User authenticated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	var req types.UpdatePreferencesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.UpdatePreferences(userID, req.PreferencesVector); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "preferences updated"})
}

func (h *AuthHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Auth endpoints
	mux.HandleFunc("/auth/signin", h.SignIn)
	mux.HandleFunc("/auth/signup", h.SignUp)
	mux.HandleFunc("/auth/signout", h.SignOut)

	// Protected auth endpoints
	mux.Handle("/auth/me", authMiddleware.RequireAuth(http.HandlerFunc(h.GetMe)))
	mux.Handle("/auth/preferences", authMiddleware.RequireAuth(http.HandlerFunc(h.UpdatePreferences)))
}
