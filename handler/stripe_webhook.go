package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/drldavis/chat-news/service"
	"github.com/stripe/stripe-go/v83"
	"github.com/stripe/stripe-go/v83/webhook"
)

type StripeWebhookHandler struct {
	signingSecret       string
	subscriptionService *service.SubscriptionService
}

func NewStripeWebhookHandler(signingSecret string, subscriptionService *service.SubscriptionService) *StripeWebhookHandler {
	return &StripeWebhookHandler{
		signingSecret:       signingSecret,
		subscriptionService: subscriptionService,
	}
}

func (h *StripeWebhookHandler) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/stripe/webhook", h.handle)
}

func (h *StripeWebhookHandler) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(1024*64)))
	if err != nil {
		slog.Error("Failed to read webhook body", "error", err)
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	sig := r.Header.Get("Stripe-Signature")
	event, err := webhook.ConstructEvent(payload, sig, h.signingSecret)
	if err != nil {
		slog.Error("Webhook signature verification failed", "error", err)
		http.Error(w, "signature verification failed", http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			slog.Error("Failed to unmarshal checkout.session", "error", err)
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		if err := h.subscriptionService.HandleCheckoutCompleted(r.Context(), &session); err != nil {
			slog.Error("Handle checkout completed failed", "error", err, "session_id", session.ID)
			http.Error(w, "processing failed", http.StatusInternalServerError)
			return
		}
	case "customer.subscription.updated", "customer.subscription.created", "customer.subscription.deleted":
		var sub stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &sub); err != nil {
			slog.Error("Failed to unmarshal subscription", "error", err)
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		if err := h.subscriptionService.HandleSubscriptionUpdated(r.Context(), &sub); err != nil {
			slog.Error("Handle subscription update failed", "error", err, "subscription_id", sub.ID, "event_type", event.Type)
			http.Error(w, "processing failed", http.StatusInternalServerError)
			return
		}
	default:
		// Ignore unhandled events
	}

	w.WriteHeader(http.StatusOK)
}
