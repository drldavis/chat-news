package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
)

type BillingHandler struct {
	subscriptionService *service.SubscriptionService
	appBaseURL          string
}

// NewBillingHandler constructs a billing handler using the provided subscription service and base URL.
func NewBillingHandler(subscriptionService *service.SubscriptionService, appBaseURL string) *BillingHandler {
	return &BillingHandler{
		subscriptionService: subscriptionService,
		appBaseURL:          appBaseURL,
	}
}

// SetupRoutes registers billing-related routes that require authentication.
func (h *BillingHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	mux.Handle("/billing/checkout", authMiddleware.RequireAuth(http.HandlerFunc(h.CreateCheckoutSession)))
	mux.Handle("/billing/portal", authMiddleware.RequireAuth(http.HandlerFunc(h.CreateBillingPortalSession)))
}

// CreateCheckoutSession starts a Stripe Checkout flow for the paid subscription plan.
func (h *BillingHandler) CreateCheckoutSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	baseURL := h.getReturnBaseURL(r)
	url, err := h.subscriptionService.CreateCheckoutSession(r.Context(), userID, baseURL)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadySubscribed) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		slog.Error("Failed to create checkout session", "user_id", userID, "error", err)
		http.Error(w, "Failed to create checkout session", http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]string{"url": url})
}

// CreateBillingPortalSession opens a Stripe Billing Portal session for the current user.
func (h *BillingHandler) CreateBillingPortalSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	baseURL := h.getReturnBaseURL(r)
	url, err := h.subscriptionService.CreateBillingPortalSession(r.Context(), userID, baseURL)
	if err != nil {
		slog.Error("Failed to create billing portal session", "user_id", userID, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]string{"url": url})
}

func (h *BillingHandler) getReturnBaseURL(r *http.Request) string {
	if h.appBaseURL != "" {
		return h.appBaseURL
	}
	scheme := "https"
	if strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1") {
		scheme = "http"
	}
	return scheme + "://" + r.Host
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("Failed to write JSON response", "error", err)
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}
