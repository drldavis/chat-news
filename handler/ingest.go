package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"google.golang.org/api/oauth2/v1"
	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/service"
)

type IngestHandler struct {
	articleService         *service.ArticleService
	schedulerServiceEmail  string
	oauth2Service         *oauth2.Service
	config                *config.Config
}

func NewIngestHandler(articleService *service.ArticleService, schedulerServiceEmail string, oauth2Service *oauth2.Service, cfg *config.Config) *IngestHandler {
	return &IngestHandler{
		articleService:        articleService,
		schedulerServiceEmail: schedulerServiceEmail,
		oauth2Service:        oauth2Service,
		config:               cfg,
	}
}

// IngestArticles handles POST /ingest
func (h *IngestHandler) IngestArticles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify the request comes from Cloud Scheduler (skip auth check when running locally)
	if !h.config.Local && !h.isValidSchedulerRequest(r) {
		http.Error(w, "Unauthorized: access denied", http.StatusUnauthorized)
		return
	}

	// Get limit from query parameter (default 200)
	limitStr := r.URL.Query().Get("limit")
	limit := 200
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	// Start ingestion process
	response, err := h.articleService.IngestArticles(limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// isValidSchedulerRequest checks if the request is from Cloud Scheduler using Google OIDC token validation
func (h *IngestHandler) isValidSchedulerRequest(r *http.Request) bool {
	// Get the Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return false
	}

	// Extract the token from "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return false
	}

	token := parts[1]

	// Validate the Google OIDC token
	return h.validateGoogleOIDCToken(r.Context(), token)
}

// validateGoogleOIDCToken validates a Google OIDC token using Google's tokeninfo service
func (h *IngestHandler) validateGoogleOIDCToken(ctx context.Context, token string) bool {
	// Use Google's OAuth2 tokeninfo service to validate the token
	call := h.oauth2Service.Tokeninfo().AccessToken(token)
	tokenInfo, err := call.Context(ctx).Do()
	if err != nil {
		fmt.Printf("Token validation failed: %v\n", err)
		return false
	}

	// Check if the token is issued by Google
	if tokenInfo.Issuer != "https://accounts.google.com" {
		fmt.Printf("Invalid issuer: %s\n", tokenInfo.Issuer)
		return false
	}

	// Check if the email matches our expected scheduler service account
	if tokenInfo.Email != h.schedulerServiceEmail {
		fmt.Printf("Invalid service account email: %s, expected: %s\n", tokenInfo.Email, h.schedulerServiceEmail)
		return false
	}

	// Check if the token has not expired
	if tokenInfo.ExpiresIn <= 0 {
		fmt.Printf("Token has expired\n")
		return false
	}

	return true
}

func (h *IngestHandler) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ingest", h.IngestArticles)
}