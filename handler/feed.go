package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
	"github.com/drldavis/chat-news/types"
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

// GetFeed handles GET /feed - supports both authenticated and unauthenticated requests
func (h *FeedHandler) GetFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check if user is authenticated (optional)
	userID, isAuthenticated := middleware.GetUserIDFromContext(r.Context())

	// Parse query parameters with defaults
	limit := h.parseLimit(r.URL.Query().Get("limit"), userID, isAuthenticated)
	offset := h.parseOffset(r.URL.Query().Get("offset"), userID, isAuthenticated)

	// Get feed based on authentication status
	var feed *types.FeedResponse
	var err error

	if isAuthenticated {
		// Authenticated users get personalized feed
		feed, err = h.articleService.GetUserFeed(userID, limit, offset)
		if err != nil {
			slog.Error("Failed to get user feed", 
				"user_id", userID, 
				"limit", limit, 
				"offset", offset, 
				"error", err)
			http.Error(w, "Failed to load articles", http.StatusInternalServerError)
			return
		}
	} else {
		// Unauthenticated users get top daily articles
		feed, err = h.articleService.GetTopDailyArticles(limit, offset)
		if err != nil {
			slog.Error("Failed to get top daily articles", 
				"limit", limit, 
				"offset", offset, 
				"error", err)
			http.Error(w, "Failed to load articles", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(feed); err != nil {
		logAttrs := []any{"error", err}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Error("Failed to encode feed response", logAttrs...)
		// Response already started, can't change status code
		return
	}
}

func (h *FeedHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Use optional auth to support both authenticated and unauthenticated requests
	mux.Handle("/feed", authMiddleware.OptionalAuth(http.HandlerFunc(h.GetFeed)))
}

// parseLimit parses and validates the limit parameter
func (h *FeedHandler) parseLimit(limitStr, userID string, isAuthenticated bool) int {
	limit := 10 // default
	if limitStr == "" {
		return limit
	}

	parsedLimit, err := strconv.Atoi(limitStr)
	if err != nil {
		logAttrs := []any{"limit", limitStr, "error", err}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Warn("Invalid limit parameter", logAttrs...)
		return limit
	}

	if parsedLimit <= 0 || parsedLimit > 50 {
		logAttrs := []any{"limit", limitStr, "valid_range", "1-50"}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Warn("Limit parameter out of range", logAttrs...)
		return limit
	}

	return parsedLimit
}

// parseOffset parses and validates the offset parameter
func (h *FeedHandler) parseOffset(offsetStr, userID string, isAuthenticated bool) int {
	offset := 0 // default
	if offsetStr == "" {
		return offset
	}

	parsedOffset, err := strconv.Atoi(offsetStr)
	if err != nil {
		logAttrs := []any{"offset", offsetStr, "error", err}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Warn("Invalid offset parameter", logAttrs...)
		return offset
	}

	if parsedOffset < 0 {
		logAttrs := []any{"offset", offsetStr, "valid_range", ">=0"}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Warn("Offset parameter out of range", logAttrs...)
		return offset
	}

	return parsedOffset
}