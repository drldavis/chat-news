package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
)

type ArticleHandler struct {
	articleService *service.ArticleService
}

func NewArticleHandler(articleService *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		articleService: articleService,
	}
}

// GetArticle handles GET /articles/{id} - supports both authenticated and unauthenticated requests
func (h *ArticleHandler) GetArticle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract article ID from URL path
	// Expected format: /articles/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 2 || pathParts[0] != "articles" {
		http.Error(w, "Invalid article path", http.StatusBadRequest)
		return
	}
	articleID := pathParts[1]

	if articleID == "" {
		http.Error(w, "Article ID is required", http.StatusBadRequest)
		return
	}

	// Check if user is authenticated (optional for article access)
	userID, isAuthenticated := middleware.GetUserIDFromContext(r.Context())

	// Get article by ID
	article, err := h.articleService.GetByID(articleID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			logAttrs := []any{"article_id", articleID, "error", err}
			if isAuthenticated {
				logAttrs = append(logAttrs, "user_id", userID)
			}
			slog.Warn("Article not found", logAttrs...)
			http.Error(w, "Article not found", http.StatusNotFound)
			return
		}

		logAttrs := []any{"article_id", articleID, "error", err}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Error("Failed to get article", logAttrs...)
		http.Error(w, "Failed to load article", http.StatusInternalServerError)
		return
	}

	// Log successful access
	logAttrs := []any{"article_id", articleID}
	if isAuthenticated {
		logAttrs = append(logAttrs, "user_id", userID)
	}
	slog.Info("Article accessed", logAttrs...)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(article); err != nil {
		logAttrs := []any{"article_id", articleID, "error", err}
		if isAuthenticated {
			logAttrs = append(logAttrs, "user_id", userID)
		}
		slog.Error("Failed to encode article response", logAttrs...)
		// Response already started, can't change status code
		return
	}
}

func (h *ArticleHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Use soft auth to return 401 for expired tokens while allowing anonymous access
	mux.Handle("/articles/", authMiddleware.SoftAuth(http.HandlerFunc(h.GetArticle)))
}