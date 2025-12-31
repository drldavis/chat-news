package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/drldavis/chat-news/service/stripebilling"
	"github.com/drldavis/chat-news/types"
	"github.com/stripe/stripe-go/v83"
	billingportal "github.com/stripe/stripe-go/v83/billingportal/session"
)

type SubscriptionService struct {
	userStore UserStore
	priceIDs  map[string]string

	billing stripebilling.Client
}

var ErrUserAlreadySubscribed = errors.New("user already subscribed")

// UserStore captures the persistence operations needed by SubscriptionService.
type UserStore interface {
	GetByID(userID string) (*types.User, error)
	GetUserByStripeCustomerID(customerID string) (*types.User, error)
	SetStripeCustomerID(userID, customerID string) error
	UpdateSubscription(userID string, subscription types.UserSubscription) error
}

type BillingProvider interface {
	CreateCustomer(ctx context.Context, user *types.User) (string, error)
	FindCustomerByEmail(ctx context.Context, email string) (string, error)
	CreateCheckoutSession(params *stripe.CheckoutSessionParams) (*stripe.CheckoutSession, error)
	GetActiveSubscription(ctx context.Context, customerID string) (*stripe.Subscription, error)
	GetSubscription(ctx context.Context, subscriptionID string) (*stripe.Subscription, error)
}

func NewSubscriptionService(userStore UserStore, billingProvider BillingProvider, priceIDs map[string]string) *SubscriptionService {
	return &SubscriptionService{
		userStore: userStore,
		priceIDs:  priceIDs,
		billing:   billingProvider,
	}
}

func (s *SubscriptionService) CreateCheckoutSession(ctx context.Context, userID, returnBaseURL string) (string, error) {
	priceID, ok := s.priceIDs["paid"]
	if !ok || priceID == "" {
		return "", fmt.Errorf("paid plan not configured")
	}
	if s.billing == nil {
		return "", fmt.Errorf("stripe billing client not configured")
	}

	user, err := s.userStore.GetByID(userID)
	if err != nil {
		return "", fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return "", fmt.Errorf("user not found")
	}

	customerID := ""
	if user.StripeCustomerID != nil {
		customerID = *user.StripeCustomerID
	}

	// If we don't have a customer ID yet, see if Stripe already has one for this email to avoid duplicating customers.
	if customerID == "" {
		foundCustomerID, err := s.billing.FindCustomerByEmail(ctx, user.Email)
		if err != nil {
			return "", fmt.Errorf("find stripe customer: %w", err)
		}
		if foundCustomerID != "" {
			customerID = foundCustomerID
			if err := s.userStore.SetStripeCustomerID(user.ID, foundCustomerID); err != nil {
				return "", fmt.Errorf("failed to persist stripe customer id: %w", err)
			}
		}
	}

	// If a Stripe customer is known (or can be found), trust Stripe as the source of truth before creating a new checkout.
	if customerID != "" {
		// Bail early when Stripe already shows any payable/incomplete subscription; avoids duplicates even if DB is stale.
		activeSub, err := s.billing.GetActiveSubscription(ctx, customerID)
		if err != nil {
			return "", fmt.Errorf("check stripe subscription: %w", err)
		}
		if activeSub != nil {
			if err := s.syncSubscriptionFromStripe(ctx, user.ID, customerID, activeSub); err != nil {
				return "", fmt.Errorf("sync subscription: %w", err)
			}
			return "", ErrUserAlreadySubscribed
		}
	}

	if customerID == "" {
		newCustomer, err := s.billing.CreateCustomer(ctx, user)
		if err != nil {
			return "", err
		}
		customerID = newCustomer
		if err := s.userStore.SetStripeCustomerID(user.ID, newCustomer); err != nil {
			return "", fmt.Errorf("failed to persist stripe customer id: %w", err)
		}
	}

	params := &stripe.CheckoutSessionParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		Customer:          stripe.String(customerID),
		ClientReferenceID: stripe.String(userID),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL: stripe.String(returnBaseURL),
		CancelURL:  stripe.String(returnBaseURL),
	}
	// Idempotency key ensures identical retries return the same Checkout Session instead of creating new ones.
	params.SetIdempotencyKey(fmt.Sprintf("checkout:%s:paid", userID))

	checkoutSession, err := s.billing.CreateCheckoutSession(params)
	if err != nil {
		return "", fmt.Errorf("failed to create checkout session: %w", err)
	}

	return checkoutSession.URL, nil
}

func (s *SubscriptionService) CreateBillingPortalSession(ctx context.Context, userID, returnBaseURL string) (string, error) {
	user, err := s.userStore.GetByID(userID)
	if err != nil {
		return "", fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return "", fmt.Errorf("user not found")
	}
	if user.StripeCustomerID == nil || *user.StripeCustomerID == "" {
		return "", fmt.Errorf("no billing profile found for user")
	}

	params := &stripe.BillingPortalSessionParams{
		Customer:  stripe.String(*user.StripeCustomerID),
		ReturnURL: stripe.String(returnBaseURL),
	}

	portalSession, err := billingportal.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create billing portal session: %w", err)
	}

	return portalSession.URL, nil
}

func (s *SubscriptionService) HandleCheckoutCompleted(ctx context.Context, sess *stripe.CheckoutSession) error {
	customerID := ""
	if sess.Customer != nil {
		customerID = sess.Customer.ID
	}
	if customerID == "" {
		return fmt.Errorf("checkout session missing customer id")
	}

	user, err := s.userStore.GetUserByStripeCustomerID(customerID)
	if err != nil {
		return fmt.Errorf("lookup user by customer id: %w", err)
	}

	// If user not found by customer ID, try looking up by ClientReferenceID
	if user == nil && sess.ClientReferenceID != "" {
		user, err = s.userStore.GetByID(sess.ClientReferenceID)
		if err != nil {
			return fmt.Errorf("lookup user by client reference: %w", err)
		}
		// If user is found, persist the customer ID
		if user != nil {
			if err := s.userStore.SetStripeCustomerID(user.ID, customerID); err != nil {
				return fmt.Errorf("persist customer id: %w", err)
			}
		}
	}

	if user == nil {
		return fmt.Errorf("user not found for customer %s", customerID)
	}

	if sess.Subscription != nil && sess.Subscription.ID != "" {
		sub, err := s.billing.GetSubscription(ctx, sess.Subscription.ID)
		if err != nil {
			return err
		}
		return s.HandleSubscriptionUpdated(ctx, sub)
	}

	return nil
}

func (s *SubscriptionService) HandleSubscriptionUpdated(ctx context.Context, sub *stripe.Subscription) error {
	if sub == nil {
		return fmt.Errorf("subscription payload is nil")
	}

	customerID := ""
	if sub.Customer != nil {
		customerID = sub.Customer.ID
	}
	if customerID == "" {
		return fmt.Errorf("subscription missing customer id")
	}

	user, err := s.userStore.GetUserByStripeCustomerID(customerID)
	if err != nil {
		return fmt.Errorf("lookup user by customer id: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found for customer %s", customerID)
	}

	update := subscriptionUpdateFromStripe(sub, customerID)
	err = s.userStore.UpdateSubscription(user.ID, update)
	if err != nil {
		return fmt.Errorf("update user subscription: %w", err)
	}

	return nil
}

// HandleSubscriptionCanceled applies a downgrade for subscription deletion events.
func (s *SubscriptionService) HandleSubscriptionCanceled(ctx context.Context, sub *stripe.Subscription) error {
	return s.HandleSubscriptionUpdated(ctx, sub)
}

// syncSubscriptionFromStripe writes Stripe subscription state back into the local user record.
func (s *SubscriptionService) syncSubscriptionFromStripe(ctx context.Context, userID, customerID string, sub *stripe.Subscription) error {
	return s.userStore.UpdateSubscription(userID, subscriptionUpdateFromStripe(sub, customerID))
}

func subscriptionUpdateFromStripe(sub *stripe.Subscription, customerID string) types.UserSubscription {
	planStatus := string(sub.Status)

	// Treat canceled subscriptions as free and clear the subscription ID.
	if sub.Status == stripe.SubscriptionStatusCanceled {
		return types.UserSubscription{
			PlanTier:         "free",
			PlanStatus:       planStatus,
			StripeCustomerID: &customerID,
		}
	}

	return types.UserSubscription{
		PlanTier:             "pro",
		PlanStatus:           planStatus,
		StripeCustomerID:     &customerID,
		StripeSubscriptionID: stripe.String(sub.ID),
	}
}
