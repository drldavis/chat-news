package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/service"
	"google.golang.org/api/idtoken"
	"google.golang.org/api/oauth2/v1"
)

type IngestHandler struct {
	articleService        *service.ArticleService
	schedulerServiceEmail string
	oauth2Service         *oauth2.Service
	config                *config.Config
	validateIDToken       func(ctx context.Context, token, audience string) (*idtoken.Payload, error)
}

func NewIngestHandler(articleService *service.ArticleService, schedulerServiceEmail string, oauth2Service *oauth2.Service, cfg *config.Config) *IngestHandler {
	return &IngestHandler{
		articleService:        articleService,
		schedulerServiceEmail: schedulerServiceEmail,
		oauth2Service:         oauth2Service,
		config:                cfg,
		validateIDToken:       idtoken.Validate,
	}
}

// IngestArticles handles POST /api/ingest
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

	proto := r.Header.Get("X-Forwarded-Proto")
	if proto == "" {
		if r.TLS != nil {
			proto = "https"
		} else {
			proto = "http"
		}
	}

	audience := ""
	if host := r.Host; host != "" {
		audience = fmt.Sprintf("%s://%s", proto, host)
	}

	// Validate the Google OIDC token
	return h.validateGoogleOIDCToken(r.Context(), token, audience)
}

// validateGoogleOIDCToken validates a Google OIDC token using Google's idtoken library
func (h *IngestHandler) validateGoogleOIDCToken(ctx context.Context, tokenString, audience string) bool {
	validator := h.validateIDToken
	if validator == nil {
		validator = idtoken.Validate
	}

	// Validate the OIDC token using Google's library
	payload, err := validator(ctx, tokenString, audience)
	if err != nil {
		fmt.Printf("OIDC token validation failed: %v\n", err)
		return false
	}

	// Check if the token is issued by Google
	if payload.Issuer != "https://accounts.google.com" {
		fmt.Printf("Invalid issuer: %s\n", payload.Issuer)
		return false
	}

	emailClaim, ok := payload.Claims["email"].(string)
	if !ok || emailClaim == "" {
		fmt.Printf("OIDC token missing email claim for subject: %s\n", payload.Subject)
		return false
	}

	// Verify the email matches the expected service account email
	if emailClaim != h.schedulerServiceEmail {
		fmt.Printf("Invalid service account email: %s, expected: %s\n", emailClaim, h.schedulerServiceEmail)
		return false
	}

	return true
}

func (h *IngestHandler) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ingest", h.IngestArticles)
}
