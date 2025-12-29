package stripebilling

import (
	"context"
	"fmt"

	"github.com/drldavis/chat-news/types"
	"github.com/stripe/stripe-go/v83"
	"github.com/stripe/stripe-go/v83/checkout/session"
)

// Client captures the Stripe interactions used by subscription flows.
type Client interface {
	FindCustomerByEmail(ctx context.Context, email string) (string, error)
	GetActiveSubscription(ctx context.Context, customerID string) (*stripe.Subscription, error)
	GetSubscription(ctx context.Context, subscriptionID string) (*stripe.Subscription, error)
	CreateCustomer(ctx context.Context, user *types.User) (string, error)
	CreateCheckoutSession(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error)
}

// New constructs a real Stripe-backed client.
func New(stripeClient *stripe.Client) Client {
	if stripeClient == nil {
		return nil
	}
	return &client{stripe: stripeClient}
}

type client struct {
	stripe *stripe.Client
}

func (c *client) GetActiveSubscription(ctx context.Context, customerID string) (*stripe.Subscription, error) {
	params := &stripe.SubscriptionListParams{
		Customer: stripe.String(customerID),
		Status:   stripe.String("all"),
	}
	params.Context = ctx

	iter := c.stripe.V1Subscriptions.List(ctx, params)
	for sub, err := range iter {
		if err != nil {
			return nil, fmt.Errorf("list stripe subscriptions: %w", err)
		}
		if activeSubscriptionStatuses[sub.Status] {
			return sub, nil
		}
	}

	return nil, nil
}

func (c *client) CreateCustomer(ctx context.Context, user *types.User) (string, error) {
	params := &stripe.CustomerCreateParams{
		Email: stripe.String(user.Email),
	}

	created, err := c.stripe.V1Customers.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("failed to create stripe customer: %w", err)
	}

	return created.ID, nil
}

// FindCustomerByEmail returns the first Stripe customer that matches the email, if any.
func (c *client) FindCustomerByEmail(ctx context.Context, email string) (string, error) {
	params := &stripe.CustomerListParams{
		Email: stripe.String(email),
	}
	params.Context = ctx

	iter := c.stripe.V1Customers.List(ctx, params)
	for customer, err := range iter {
		if err != nil {
			return "", fmt.Errorf("list stripe customers: %w", err)
		}
		if customer != nil && customer.ID != "" {
			return customer.ID, nil
		}
	}

	return "", nil
}

func (c *client) CreateCheckoutSession(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error) {
	return session.New(params)
}

func (c *client) GetSubscription(ctx context.Context, subscriptionID string) (*stripe.Subscription, error) {
	sub, err := c.stripe.V1Subscriptions.Retrieve(ctx, subscriptionID, nil)
	if err != nil {
		return nil, fmt.Errorf("retrieve subscription %s: %w", subscriptionID, err)
	}
	return sub, nil
}

var activeSubscriptionStatuses = map[stripe.SubscriptionStatus]bool{
	stripe.SubscriptionStatusActive:            true,
	stripe.SubscriptionStatusTrialing:          true,
	stripe.SubscriptionStatusPastDue:           true,
	stripe.SubscriptionStatusUnpaid:            true,
	stripe.SubscriptionStatusIncomplete:        true,
	stripe.SubscriptionStatusIncompleteExpired: true,
}
