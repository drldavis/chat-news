package handler

import (
	"encoding/json"
	"log/slog"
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

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		slog.Error("Failed to load user metadata",
			"user_id", userID,
			"error", err)
		http.Error(w, "Failed to load user", http.StatusInternalServerError)
		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	response := map[string]any{
		"user": user,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error("Failed to encode current user response",
			"user_id", userID,
			"error", err)
	}
}

func (h *UserHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	var req types.UpdatePreferencesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode update preferences request",
			"user_id", userID,
			"error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.UpdatePreferences(userID, req.PreferencesVector); err != nil {
		slog.Error("Failed to update user preferences",
			"user_id", userID,
			"error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "preferences updated"}); err != nil {
		slog.Error("Failed to encode update preferences response",
			"user_id", userID,
			"error", err)
	}
}

func (h *UserHandler) GetTopics(w http.ResponseWriter, r *http.Request) {
	topics, err := h.userService.GetTopics()
	if err != nil {
		slog.Error("Failed to get topics", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"topics": topics,
	}); err != nil {
		slog.Error("Failed to encode topics response", "error", err)
	}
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
		slog.Error("Failed to decode complete onboarding request",
			"user_id", userID,
			"error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.CompleteOnboarding(userID, req.SelectedTopics); err != nil {
		slog.Error("Failed to complete onboarding",
			"user_id", userID,
			"error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "onboarding completed"}); err != nil {
		slog.Error("Failed to encode complete onboarding response",
			"user_id", userID,
			"error", err)
	}
}
