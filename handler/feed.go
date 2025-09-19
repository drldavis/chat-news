package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/drldavis/chat-news/config"
	appErrors "github.com/drldavis/chat-news/errors"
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

// GetFeed handles GET /feed - requires authentication
func (h *FeedHandler) GetFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// User is guaranteed to be authenticated due to RequireAuth middleware
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusInternalServerError)
		return
	}

	// Parse query parameters with defaults
	limit := h.parseLimit(r.URL.Query().Get("limit"), userID, true)
	offset := h.parseOffset(r.URL.Query().Get("offset"), userID, true)

	// Get personalized feed for authenticated user
	feed, err := h.articleService.GetUserFeed(userID, limit, offset)
	if err != nil {
		// Check if this is a preference vector requirement error
		var prefError appErrors.PreferenceVectorRequiredError
		if errors.As(err, &prefError) {
			slog.Info("User preference vector required", "user_id", prefError.UserID)

			// Send structured error response
			errorResponse := appErrors.NewErrorResponse(
				prefError.Code,
				prefError.Error(),
				map[string]any{"user_id": prefError.UserID},
			)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(errorResponse)
			return
		}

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
		return
	}
}

// GetTopStoriesFeed handles GET /feed/top-stories - requires authentication
func (h *FeedHandler) GetTopStoriesFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// User is guaranteed to be authenticated due to RequireAuth middleware
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusInternalServerError)
		return
	}

	// Parse query parameters with defaults
	limit := h.parseLimit(r.URL.Query().Get("limit"), userID, true)
	offset := h.parseOffset(r.URL.Query().Get("offset"), userID, true)

	// Get top stories feed (HN score with time decay)
	feed, err := h.articleService.GetTopStoriesFeed(limit, offset)
	if err != nil {
		slog.Error("Failed to get top stories feed",
			"user_id", userID,
			"limit", limit,
			"offset", offset,
			"error", err)
		http.Error(w, "Failed to load articles", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(feed); err != nil {
		slog.Error("Failed to encode top stories feed response",
			"user_id", userID,
			"error", err)
		// Response already started, can't change status code
		return
	}
}

func (h *FeedHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Require authentication for all feed endpoints to match frontend behavior
	mux.Handle("/feed", authMiddleware.RequireAuth(http.HandlerFunc(h.GetFeed)))
	mux.Handle("/feed/top-stories", authMiddleware.RequireAuth(http.HandlerFunc(h.GetTopStoriesFeed)))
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
