package store

import (
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/drldavis/chat-news/types"
	"github.com/jmoiron/sqlx"
)

func newMockUserStore(t *testing.T) (*UserStore, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	cleanup := func() {
		db.Close()
	}

	return NewUserStore(sqlx.NewDb(db, "sqlmock")), mock, cleanup
}

func TestUserStore_GetUserByFirebaseID(t *testing.T) {
	store, mock, cleanup := newMockUserStore(t)
	defer cleanup()

	query := `
                SELECT id, firebase_user_id, email, daily_token_usage, preferences_vector,
                       plan_tier, plan_status, stripe_customer_id, stripe_subscription_id,
                       plan_renews_at, current_period_start, current_period_end,
                       created_at, last_active, onboarding_completed
                FROM users
                WHERE firebase_user_id = $1
        `

	now := time.Now()
	userID := "user-123"

	rows := sqlmock.NewRows([]string{
		"id", "firebase_user_id", "email", "daily_token_usage", "preferences_vector",
		"plan_tier", "plan_status", "stripe_customer_id", "stripe_subscription_id",
		"plan_renews_at", "current_period_start", "current_period_end",
		"created_at", "last_active", "onboarding_completed",
	}).AddRow(
		userID,
		"firebase-1",
		"user@example.com",
		42,
		"[]",
		"pro",
		"active",
		nil,
		nil,
		nil,
		nil,
		nil,
		now,
		now,
		true,
	)

	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs("firebase-1").WillReturnRows(rows)

	usageQuery := `
                SELECT user_id, usage_date, chat_requests, articles_started
                FROM user_daily_usage
                WHERE user_id = $1 AND usage_date = $2::date
        `

	usageDate := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	usageRows := sqlmock.NewRows([]string{"user_id", "usage_date", "chat_requests", "articles_started"}).
		AddRow(userID, usageDate, 3, 1)

	mock.ExpectQuery(regexp.QuoteMeta(usageQuery)).
		WithArgs(userID, sqlmock.AnyArg()).
		WillReturnRows(usageRows)

	user, err := store.GetUserByFirebaseID("firebase-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user == nil {
		t.Fatalf("expected user, got nil")
	}

	if user.PlanTier != "pro" {
		t.Errorf("expected plan tier pro, got %s", user.PlanTier)
	}

	if user.PlanStatus != "active" {
		t.Errorf("expected plan status active, got %s", user.PlanStatus)
	}

	if user.DailyUsage == nil {
		t.Fatalf("expected daily usage to be loaded")
	}

	if user.DailyUsage.ChatRequests != 3 {
		t.Errorf("expected 3 chat requests, got %d", user.DailyUsage.ChatRequests)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUserStore_UpsertDailyUsage(t *testing.T) {
	store, mock, cleanup := newMockUserStore(t)
	defer cleanup()

	query := `
                INSERT INTO user_daily_usage (user_id, usage_date, chat_requests, articles_started)
                VALUES ($1, $2::date, $3, $4)
                ON CONFLICT (user_id, usage_date) DO UPDATE SET
                        chat_requests = user_daily_usage.chat_requests + EXCLUDED.chat_requests,
                        articles_started = user_daily_usage.articles_started + EXCLUDED.articles_started,
                        updated_at = NOW()
                RETURNING user_id, usage_date, chat_requests, articles_started
        `

	usageDate := time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs("user-123", sqlmock.AnyArg(), 2, 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "usage_date", "chat_requests", "articles_started"}).
			AddRow("user-123", usageDate, 5, 4))

	usage, err := store.UpsertDailyUsage("user-123", usageDate, 2, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if usage.ChatRequests != 5 {
		t.Errorf("expected chat requests to be 5, got %d", usage.ChatRequests)
	}

	if usage.ArticlesStarted != 4 {
		t.Errorf("expected articles started to be 4, got %d", usage.ArticlesStarted)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUserStore_UpdateSubscription(t *testing.T) {
	store, mock, cleanup := newMockUserStore(t)
	defer cleanup()

	planRenewsAt := time.Now().UTC()
	periodStart := planRenewsAt.Add(-24 * time.Hour)
	periodEnd := planRenewsAt.Add(24 * time.Hour)
	customerID := "cus_123"
	subscriptionID := "sub_123"

	query := `
                UPDATE users
                SET plan_tier = $1,
                    plan_status = $2,
                    stripe_customer_id = $3,
                    stripe_subscription_id = $4,
                    plan_renews_at = $5,
                    current_period_start = $6,
                    current_period_end = $7
                WHERE id = $8
        `

	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs("pro", "active", &customerID, &subscriptionID, &planRenewsAt, &periodStart, &periodEnd, "user-123").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := store.UpdateSubscription("user-123", types.UserSubscription{
		PlanTier:             "pro",
		PlanStatus:           "active",
		StripeCustomerID:     &customerID,
		StripeSubscriptionID: &subscriptionID,
		PlanRenewsAt:         &planRenewsAt,
		CurrentPeriodStart:   &periodStart,
		CurrentPeriodEnd:     &periodEnd,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
