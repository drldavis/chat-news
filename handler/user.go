package handler

import (
	"encoding/json"
	"net/http"

	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
	"github.com/drldavis/chat-news/types"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Public routes
	mux.HandleFunc("/onboarding/topics", h.GetTopics)

	// Protected routes
	mux.Handle("/users/me", authMiddleware.RequireAuth(http.HandlerFunc(h.GetCurrentUser)))
	mux.Handle("/users/preferences", authMiddleware.RequireAuth(http.HandlerFunc(h.UpdatePreferences)))
	mux.Handle("/onboarding/complete", authMiddleware.RequireAuth(http.HandlerFunc(h.CompleteOnboarding)))
}

func (h *UserHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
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

func (h *UserHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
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

func (h *UserHandler) GetTopics(w http.ResponseWriter, r *http.Request) {
	topics, err := h.userService.GetTopics()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"topics": topics,
	})
}

func (h *UserHandler) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	var req struct {
		SelectedTopics []string `json:"selected_topics"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.CompleteOnboarding(userID, req.SelectedTopics); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "onboarding completed"})
}
