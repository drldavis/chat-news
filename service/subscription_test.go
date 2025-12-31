package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/drldavis/chat-news/types"
	"github.com/stripe/stripe-go/v83"
)

// Ensure we refuse checkout when Stripe already shows an active subscription.
func TestCreateCheckoutSession_BlocksWhenStripeHasSubscription(t *testing.T) {
	store := &mockUserStore{
		t: t,
		getByIDFn: func(_ string) (*types.User, error) {
			return &types.User{
				ID:               "user-1",
				Email:            "user@example.com",
				PlanTier:         "free",
				StripeCustomerID: stripe.String("cus_123"),
			}, nil
		},
	}

	var updated bool
	store.updateSubscriptionFn = func(_ string, sub types.UserSubscription) error {
		updated = true
		if sub.PlanStatus != string(stripe.SubscriptionStatusActive) {
			return fmt.Errorf("expected active status")
		}
		return nil
	}

	billing := &mockStripeBilling{
		t: t,
		getActiveSubscriptionFn: func(_ context.Context, _ string) (*stripe.Subscription, error) {
			return &stripe.Subscription{ID: "sub_active", Status: stripe.SubscriptionStatusActive}, nil
		},
	}

	svc := NewSubscriptionService(store, billing, map[string]string{"paid": "price_123"})

	_, err := svc.CreateCheckoutSession(context.Background(), "user-1", "https://example.com")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if err != ErrUserAlreadySubscribed {
		t.Fatalf("expected ErrUserAlreadySubscribed, got %v", err)
	}

	if !updated {
		t.Fatalf("expected subscription to be synced")
	}
}

// Reuse existing Stripe customer, set idempotency key, and create a checkout session.
func TestCreateCheckoutSession_ReusesExistingCustomerAndCreatesSession(t *testing.T) {
	var setCustomerCalled bool
	store := &mockUserStore{
		t: t,
		getByIDFn: func(_ string) (*types.User, error) {
			return &types.User{ID: "user-1", Email: "user@example.com"}, nil
		},
		setCustomerIDFn: func(_ string, id string) error {
			setCustomerCalled = true
			if id != "cus_abc" {
				return fmt.Errorf("unexpected customer id %s", id)
			}
			return nil
		},
	}

	billing := &mockStripeBilling{
		t: t,
		findCustomerFn: func(_ context.Context, email string) (string, error) {
			if email != "user@example.com" {
				return "", fmt.Errorf("unexpected email %s", email)
			}
			return "cus_abc", nil
		},
		getActiveSubscriptionFn: func(_ context.Context, _ string) (*stripe.Subscription, error) {
			return nil, nil
		},
		createCheckoutSessionFn: func(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error) {
			if got := params.GetParams().IdempotencyKey; got == nil || !strings.HasPrefix(*got, "checkout:user-1:") {
				return nil, fmt.Errorf("missing idempotency key, got %v", got)
			}
			if got := params.Customer; got == nil || *got != "cus_abc" {
				return nil, fmt.Errorf("expected customer cus_abc, got %v", got)
			}
			return &stripe.CheckoutSession{ID: "cs_test", URL: "https://stripe.test/checkout"}, nil
		},
	}

	svc := NewSubscriptionService(store, billing, map[string]string{"paid": "price_123"})

	url, err := svc.CreateCheckoutSession(context.Background(), "user-1", "https://example.com/return")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if url != "https://stripe.test/checkout" {
		t.Fatalf("expected checkout url, got %s", url)
	}

	if !setCustomerCalled {
		t.Fatalf("expected customer id to be persisted")
	}
}

// Create a Stripe customer when none exists and proceed to checkout creation.
func TestCreateCheckoutSession_CreatesCustomerWhenNoneFound(t *testing.T) {
	var setCustomerCalled bool
	store := &mockUserStore{
		t: t,
		getByIDFn: func(_ string) (*types.User, error) {
			return &types.User{ID: "user-1", Email: "user@example.com"}, nil
		},
		setCustomerIDFn: func(_ string, id string) error {
			setCustomerCalled = true
			if id != "cus_new" {
				return fmt.Errorf("unexpected customer id %s", id)
			}
			return nil
		},
	}

	billing := &mockStripeBilling{
		t:              t,
		findCustomerFn: func(context.Context, string) (string, error) { return "", nil },
		createCustomerFn: func(context.Context, *types.User) (string, error) {
			return "cus_new", nil
		},
		createCheckoutSessionFn: func(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error) {
			if got := params.Customer; got == nil || *got != "cus_new" {
				return nil, fmt.Errorf("expected customer cus_new, got %v", got)
			}
			return &stripe.CheckoutSession{ID: "cs_new", URL: "https://stripe.test/new"}, nil
		},
	}

	svc := NewSubscriptionService(store, billing, map[string]string{"paid": "price_123"})

	url, err := svc.CreateCheckoutSession(context.Background(), "user-1", "https://example.com/return")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if url != "https://stripe.test/new" {
		t.Fatalf("expected checkout url, got %s", url)
	}

	if !setCustomerCalled {
		t.Fatalf("expected customer id to be persisted")
	}
}

// Fail fast when the paid price is not configured.
func TestCreateCheckoutSession_RequiresPaidPrice(t *testing.T) {
	svc := NewSubscriptionService(nil, nil, map[string]string{})

	_, err := svc.CreateCheckoutSession(context.Background(), "user-1", "https://example.com")
	if err == nil || !strings.Contains(err.Error(), "paid plan not configured") {
		t.Fatalf("expected missing paid plan error, got %v", err)
	}
}

// Surface errors when checking for existing Stripe subscriptions.
func TestCreateCheckoutSession_PropagatesStripeLookupError(t *testing.T) {
	store := &mockUserStore{
		t: t,
		getByIDFn: func(_ string) (*types.User, error) {
			return &types.User{
				ID:               "user-1",
				Email:            "user@example.com",
				StripeCustomerID: stripe.String("cus_123"),
			}, nil
		},
	}

	billing := &mockStripeBilling{
		t: t,
		getActiveSubscriptionFn: func(_ context.Context, _ string) (*stripe.Subscription, error) {
			return nil, fmt.Errorf("stripe temporarily unavailable")
		},
	}

	svc := NewSubscriptionService(store, billing, map[string]string{"paid": "price_123"})

	_, err := svc.CreateCheckoutSession(context.Background(), "user-1", "https://example.com")
	if err == nil || !strings.Contains(err.Error(), "check stripe subscription") {
		t.Fatalf("expected propagated stripe lookup error, got %v", err)
	}
}

func TestHandleSubscriptionUpdated_DowngradesCanceled(t *testing.T) {
	// Canceled subscriptions should downgrade to free and clear the subscription id.
	store := &mockUserStore{
		t: t,
		getUserByStripeIDFn: func(customerID string) (*types.User, error) {
			if customerID != "cus_123" {
				return nil, fmt.Errorf("unexpected customer id %s", customerID)
			}
			return &types.User{ID: "user-1"}, nil
		},
		updateSubscriptionFn: func(userID string, sub types.UserSubscription) error {
			if userID != "user-1" {
				return fmt.Errorf("unexpected user id %s", userID)
			}
			if sub.PlanTier != "free" {
				return fmt.Errorf("expected free tier, got %s", sub.PlanTier)
			}
			if sub.PlanStatus != string(stripe.SubscriptionStatusCanceled) {
				return fmt.Errorf("expected canceled status, got %s", sub.PlanStatus)
			}
			if sub.StripeSubscriptionID != nil {
				return fmt.Errorf("expected subscription id to be cleared, got %v", sub.StripeSubscriptionID)
			}
			if sub.StripeCustomerID == nil || *sub.StripeCustomerID != "cus_123" {
				return fmt.Errorf("expected customer id cus_123, got %v", sub.StripeCustomerID)
			}
			return nil
		},
	}

	svc := NewSubscriptionService(store, nil, nil)
	sub := &stripe.Subscription{
		ID:     "sub_canceled",
		Status: stripe.SubscriptionStatusCanceled,
		Customer: &stripe.Customer{
			ID: "cus_123",
		},
	}

	if err := svc.HandleSubscriptionUpdated(context.Background(), sub); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleSubscriptionUpdated_StoresActiveSubscription(t *testing.T) {
	// Active subscriptions should persist pro tier and subscription id.
	store := &mockUserStore{
		t: t,
		getUserByStripeIDFn: func(customerID string) (*types.User, error) {
			if customerID != "cus_123" {
				return nil, fmt.Errorf("unexpected customer id %s", customerID)
			}
			return &types.User{ID: "user-1"}, nil
		},
		updateSubscriptionFn: func(userID string, sub types.UserSubscription) error {
			if userID != "user-1" {
				return fmt.Errorf("unexpected user id %s", userID)
			}
			if sub.PlanTier != "pro" {
				return fmt.Errorf("expected pro tier, got %s", sub.PlanTier)
			}
			if sub.PlanStatus != string(stripe.SubscriptionStatusActive) {
				return fmt.Errorf("expected active status, got %s", sub.PlanStatus)
			}
			if sub.StripeSubscriptionID == nil || *sub.StripeSubscriptionID != "sub_active" {
				return fmt.Errorf("expected subscription id sub_active, got %v", sub.StripeSubscriptionID)
			}
			return nil
		},
	}

	svc := NewSubscriptionService(store, nil, nil)
	sub := &stripe.Subscription{
		ID:     "sub_active",
		Status: stripe.SubscriptionStatusActive,
		Customer: &stripe.Customer{
			ID: "cus_123",
		},
	}

	if err := svc.HandleSubscriptionUpdated(context.Background(), sub); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type mockUserStore struct {
	t *testing.T

	getByIDFn            func(userID string) (*types.User, error)
	getUserByStripeIDFn  func(customerID string) (*types.User, error)
	setCustomerIDFn      func(userID, customerID string) error
	updateSubscriptionFn func(userID string, subscription types.UserSubscription) error
}

func (m *mockUserStore) GetByID(userID string) (*types.User, error) {
	if m.getByIDFn == nil {
		m.t.Fatalf("unexpected call to GetByID")
	}
	return m.getByIDFn(userID)
}

func (m *mockUserStore) GetUserByStripeCustomerID(customerID string) (*types.User, error) {
	if m.getUserByStripeIDFn == nil {
		m.t.Fatalf("unexpected call to GetUserByStripeCustomerID")
	}
	return m.getUserByStripeIDFn(customerID)
}

func (m *mockUserStore) SetStripeCustomerID(userID, customerID string) error {
	if m.setCustomerIDFn == nil {
		m.t.Fatalf("unexpected call to SetStripeCustomerID")
	}
	return m.setCustomerIDFn(userID, customerID)
}

func (m *mockUserStore) UpdateSubscription(userID string, subscription types.UserSubscription) error {
	if m.updateSubscriptionFn == nil {
		m.t.Fatalf("unexpected call to UpdateSubscription")
	}
	return m.updateSubscriptionFn(userID, subscription)
}

type mockStripeBilling struct {
	t *testing.T

	findCustomerFn          func(ctx context.Context, email string) (string, error)
	getActiveSubscriptionFn func(ctx context.Context, customerID string) (*stripe.Subscription, error)
	getSubscriptionFn       func(ctx context.Context, subscriptionID string) (*stripe.Subscription, error)
	createCustomerFn        func(ctx context.Context, user *types.User) (string, error)
	createCheckoutSessionFn func(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error)
}

func (m *mockStripeBilling) FindCustomerByEmail(ctx context.Context, email string) (string, error) {
	if m.findCustomerFn == nil {
		m.t.Fatalf("unexpected call to FindCustomerByEmail")
	}
	return m.findCustomerFn(ctx, email)
}

func (m *mockStripeBilling) GetActiveSubscription(ctx context.Context, customerID string) (*stripe.Subscription, error) {
	if m.getActiveSubscriptionFn == nil {
		m.t.Fatalf("unexpected call to GetActiveSubscription")
	}
	return m.getActiveSubscriptionFn(ctx, customerID)
}

func (m *mockStripeBilling) GetSubscription(ctx context.Context, subscriptionID string) (*stripe.Subscription, error) {
	if m.getSubscriptionFn == nil {
		m.t.Fatalf("unexpected call to GetSubscription")
	}
	return m.getSubscriptionFn(ctx, subscriptionID)
}

func (m *mockStripeBilling) CreateCustomer(ctx context.Context, user *types.User) (string, error) {
	if m.createCustomerFn == nil {
		m.t.Fatalf("unexpected call to CreateCustomer")
	}
	return m.createCustomerFn(ctx, user)
}

func (m *mockStripeBilling) CreateCheckoutSession(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error) {
	if m.createCheckoutSessionFn == nil {
		m.t.Fatalf("unexpected call to CreateCheckoutSession")
	}
	return m.createCheckoutSessionFn(params)
}
