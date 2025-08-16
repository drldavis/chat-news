package handler

import (
	"encoding/json"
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
		}
	}

	offset := 0 // default
	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	// Get user feed
	feed, err := h.articleService.GetUserFeed(userID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(feed)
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