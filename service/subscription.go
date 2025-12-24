package service

import (
	"context"
	"fmt"

	"github.com/drldavis/chat-news/store"
	"github.com/drldavis/chat-news/types"
	"github.com/stripe/stripe-go/v83"
	billingportal "github.com/stripe/stripe-go/v83/billingportal/session"
	"github.com/stripe/stripe-go/v83/checkout/session"
)

type SubscriptionService struct {
	userStore    *store.UserStore
	stripeClient *stripe.Client
	priceIDs     map[string]string
}

func NewSubscriptionService(userStore *store.UserStore, stripeClient *stripe.Client, priceIDs map[string]string) *SubscriptionService {
	return &SubscriptionService{
		userStore:    userStore,
		stripeClient: stripeClient,
		priceIDs:     priceIDs,
	}
}

func (s *SubscriptionService) CreateCheckoutSession(ctx context.Context, userID, returnBaseURL string) (string, error) {
	priceID, ok := s.priceIDs["paid"]
	if !ok || priceID == "" {
		return "", fmt.Errorf("paid plan not configured")
	}

	user, err := s.userStore.GetByID(userID)
	if err != nil {
		return "", fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return "", fmt.Errorf("user not found")
	}

	customerID := user.StripeCustomerID
	if customerID == nil || *customerID == "" {
		newCustomer, err := s.createCustomer(ctx, user)
		if err != nil {
			return "", err
		}
		customerID = &newCustomer
		if err := s.userStore.SetStripeCustomerID(user.ID, newCustomer); err != nil {
			return "", fmt.Errorf("failed to persist stripe customer id: %w", err)
		}
	}

	params := &stripe.CheckoutSessionParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		Customer:          stripe.String(*customerID),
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

	checkoutSession, err := session.New(params)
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

func (s *SubscriptionService) createCustomer(ctx context.Context, user *types.User) (string, error) {
	params := &stripe.CustomerCreateParams{
		Email: stripe.String(user.Email),
	}

	created, err := s.stripeClient.V1Customers.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("failed to create stripe customer: %w", err)
	}

	return created.ID, nil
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
		sub, err := s.stripeClient.V1Subscriptions.Retrieve(ctx, sess.Subscription.ID, nil)
		if err != nil {
			return fmt.Errorf("retrieve subscription %s: %w", sess.Subscription.ID, err)
		}
		return s.HandleSubscriptionUpdated(ctx, sub)
	}

	return nil
}

func (s *SubscriptionService) HandleSubscriptionUpdated(ctx context.Context, sub *stripe.Subscription) error {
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

	planStatus := string(sub.Status)

	err = s.userStore.UpdateSubscription(user.ID, types.UserSubscription{
		PlanTier:             "pro",
		PlanStatus:           planStatus,
		StripeCustomerID:     &customerID,
		StripeSubscriptionID: stripe.String(sub.ID),
	})
	if err != nil {
		return fmt.Errorf("update user subscription: %w", err)
	}

	return nil
}
