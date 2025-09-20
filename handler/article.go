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

// GetArticle handles GET /articles/{id} - requires authentication
func (h *ArticleHandler) GetArticle(w http.ResponseWriter, r *http.Request) {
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

	// Get article by ID
	article, err := h.articleService.GetByID(articleID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			slog.Warn("Article not found",
				"article_id", articleID,
				"user_id", userID,
				"error", err)
			http.Error(w, "Article not found", http.StatusNotFound)
			return
		}

		slog.Error("Failed to get article",
			"article_id", articleID,
			"user_id", userID,
			"error", err)
		http.Error(w, "Failed to load article", http.StatusInternalServerError)
		return
	}

	// Log successful access
	slog.Info("Article accessed",
		"article_id", articleID,
		"user_id", userID)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(article); err != nil {
		slog.Error("Failed to encode article response",
			"article_id", articleID,
			"user_id", userID,
			"error", err)
		// Response already started, can't change status code
		return
	}
}

func (h *ArticleHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Require authentication for article access to match frontend behavior
	mux.Handle("/articles/", authMiddleware.RequireAuth(http.HandlerFunc(h.GetArticle)))
}