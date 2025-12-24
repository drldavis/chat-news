package connection

import "github.com/stripe/stripe-go/v83"

// NewStripeClient initializes a Stripe client using the provided secret key.
func NewStripeClient(secretKey string) *stripe.Client {
	return stripe.NewClient(secretKey)
}
