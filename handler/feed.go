package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
)

type FeedHandler struct {
	articleService *service.ArticleService
	config         *config.Config
}

func NewFeedHandler(articleService *service.ArticleService, cfg *config.Config) *FeedHandler {
	return &FeedHandler{
		articleService: articleService,
		config:         cfg,
	}
}

// GetFeed handles GET /feed
func (h *FeedHandler) GetFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user ID from auth context (or use demo user for local development)
	var userID string
	if h.config.Local {
		// For local development, use a demo user ID (valid UUID format)
		userID = "00000000-0000-0000-0000-000000000001"
	} else {
		var ok bool
		userID, ok = middleware.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "User ID not found in context", http.StatusUnauthorized)
			return
		}
	}

	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 50 {
			limit = parsedLimit
		} else if err != nil {
			slog.Warn("Invalid limit parameter", 
				"limit", limitStr, 
				"user_id", userID, 
				"error", err)
		} else {
			slog.Warn("Limit parameter out of range", 
				"limit", limitStr, 
				"user_id", userID, 
				"valid_range", "1-50")
		}
	}

	offset := 0 // default
	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		} else if err != nil {
			slog.Warn("Invalid offset parameter", 
				"offset", offsetStr, 
				"user_id", userID, 
				"error", err)
		} else {
			slog.Warn("Offset parameter out of range", 
				"offset", offsetStr, 
				"user_id", userID, 
				"valid_range", ">=0")
		}
	}

	// Get user feed
	feed, err := h.articleService.GetUserFeed(userID, limit, offset)
	if err != nil {
		slog.Error("Failed to get user feed", 
			"user_id", userID, 
			"limit", limit, 
			"offset", offset, 
			"error", err)
		http.Error(w, "Failed to load articles", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(feed); err != nil {
		slog.Error("Failed to encode feed response", 
			"user_id", userID, 
			"error", err)
		// Response already started, can't change status code
		return
	}
}

func (h *FeedHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	if h.config.Local {
		// For local development, bypass auth
		mux.HandleFunc("/feed", h.GetFeed)
	} else {
		// For production, require auth
		mux.Handle("/feed", authMiddleware.RequireAuth(http.HandlerFunc(h.GetFeed)))
	}
}