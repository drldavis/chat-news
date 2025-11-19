package types

import (
	"time"
)

type User struct {
	ID                   string          `json:"id" db:"id"`
	FirebaseUserID       string          `json:"firebase_user_id" db:"firebase_user_id"`
	Email                string          `json:"email" db:"email"`
	DailyTokenUsage      int             `json:"daily_token_usage" db:"daily_token_usage"`
	PreferencesVector    Vector          `json:"preferences_vector" db:"preferences_vector"`
	PlanTier             string          `json:"plan_tier" db:"plan_tier"`
	PlanStatus           string          `json:"plan_status" db:"plan_status"`
	StripeCustomerID     *string         `json:"stripe_customer_id,omitempty" db:"stripe_customer_id"`
	StripeSubscriptionID *string         `json:"stripe_subscription_id,omitempty" db:"stripe_subscription_id"`
	PlanRenewsAt         *time.Time      `json:"plan_renews_at,omitempty" db:"plan_renews_at"`
	CurrentPeriodStart   *time.Time      `json:"current_period_start,omitempty" db:"current_period_start"`
	CurrentPeriodEnd     *time.Time      `json:"current_period_end,omitempty" db:"current_period_end"`
	CreatedAt            time.Time       `json:"created_at" db:"created_at"`
	LastActive           time.Time       `json:"last_active" db:"last_active"`
	OnboardingCompleted  bool            `json:"onboarding_completed" db:"onboarding_completed"`
	DailyUsage           *UserDailyUsage `json:"daily_usage,omitempty" db:"-"`
}

type CreateUserRequest struct {
	FirebaseUserID string `json:"firebase_user_id" db:"firebase_user_id"`
	Email          string `json:"email" db:"email"`
}

type UserDailyUsage struct {
	UserID          string    `json:"user_id" db:"user_id"`
	UsageDate       time.Time `json:"usage_date" db:"usage_date"`
	ChatRequests    int       `json:"chat_requests" db:"chat_requests"`
	ArticlesStarted int       `json:"articles_started" db:"articles_started"`
}

type UserSubscription struct {
	PlanTier             string     `json:"plan_tier" db:"plan_tier"`
	PlanStatus           string     `json:"plan_status" db:"plan_status"`
	StripeCustomerID     *string    `json:"stripe_customer_id,omitempty" db:"stripe_customer_id"`
	StripeSubscriptionID *string    `json:"stripe_subscription_id,omitempty" db:"stripe_subscription_id"`
	PlanRenewsAt         *time.Time `json:"plan_renews_at,omitempty" db:"plan_renews_at"`
	CurrentPeriodStart   *time.Time `json:"current_period_start,omitempty" db:"current_period_start"`
	CurrentPeriodEnd     *time.Time `json:"current_period_end,omitempty" db:"current_period_end"`
}

type UpdatePreferencesRequest struct {
	PreferencesVector Vector `json:"preferences_vector"`
}

type Topic struct {
	ID          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	Embedding   Vector `json:"embedding" db:"embedding"`
}

// ChatMessage represents a message in a chat conversation
type ChatMessage struct {
	ID             string    `json:"id" db:"id"`
	UserID         string    `json:"user_id" db:"user_id"`
	ArticleID      string    `json:"article_id" db:"article_id"`
	Role           string    `json:"role" db:"role"` // 'user' or 'assistant'
	Content        string    `json:"content" db:"content"`
	ConversationID string    `json:"conversation_id,omitempty" db:"conversation_id"` // OpenAI conversation container ID
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}
