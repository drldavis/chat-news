package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/drldavis/chat-news/types"
	"github.com/jmoiron/sqlx"
)

type UserStore struct {
	db *sqlx.DB
}

func NewUserStore(db *sqlx.DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) CreateUser(user *types.CreateUserRequest) (*types.User, error) {
	query := `
                INSERT INTO users (firebase_user_id, email)
                VALUES (:firebase_user_id, :email)
                RETURNING id, firebase_user_id, email, daily_token_usage, preferences_vector,
                          plan_tier, plan_status, stripe_customer_id, stripe_subscription_id,
                          plan_renews_at, current_period_start, current_period_end,
                          created_at, last_active, onboarding_completed
        `

	rows, err := s.db.NamedQuery(query, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, fmt.Errorf("no user returned after insert")
	}

	var newUser types.User
	err = rows.StructScan(&newUser)
	if err != nil {
		return nil, fmt.Errorf("failed to scan created user: %w", err)
	}

	usage, err := s.UpsertDailyUsage(newUser.ID, time.Now().UTC(), 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize daily usage: %w", err)
	}
	newUser.DailyUsage = usage

	return &newUser, nil
}

func (s *UserStore) GetUserByFirebaseID(firebaseUserID string) (*types.User, error) {
	query := `
                SELECT id, firebase_user_id, email, daily_token_usage, preferences_vector,
                       plan_tier, plan_status, stripe_customer_id, stripe_subscription_id,
                       plan_renews_at, current_period_start, current_period_end,
                       created_at, last_active, onboarding_completed
                FROM users
                WHERE firebase_user_id = $1
        `

	var user types.User
	err := s.db.QueryRowx(query, firebaseUserID).StructScan(&user)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if err := s.attachDailyUsage(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserStore) UpdatePreferences(userID string, preferences types.Vector) error {
	query := `
		UPDATE users 
		SET preferences_vector = $1, last_active = NOW()
		WHERE id = $2
	`

	_, err := s.db.Exec(query, preferences.String(), userID)
	if err != nil {
		return fmt.Errorf("failed to update user preferences: %w", err)
	}

	return nil
}

func (s *UserStore) MarkOnboardingComplete(userID string) error {
	query := `
		UPDATE users 
		SET onboarding_completed = true, last_active = NOW()
		WHERE id = $1
	`

	_, err := s.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to mark onboarding complete: %w", err)
	}

	return nil
}

func (s *UserStore) GetByID(userID string) (*types.User, error) {
	query := `
                SELECT id, firebase_user_id, email, daily_token_usage, preferences_vector,
                       plan_tier, plan_status, stripe_customer_id, stripe_subscription_id,
                       plan_renews_at, current_period_start, current_period_end,
                       created_at, last_active, onboarding_completed
                FROM users
                WHERE id = $1
        `

	var user types.User
	err := s.db.QueryRowx(query, userID).StructScan(&user)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if err := s.attachDailyUsage(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserStore) attachDailyUsage(user *types.User) error {
	now := time.Now().UTC()
	usage, err := s.GetDailyUsage(user.ID, now)
	if err != nil {
		return err
	}

	if usage == nil {
		usage, err = s.UpsertDailyUsage(user.ID, now, 0, 0)
		if err != nil {
			return fmt.Errorf("failed to initialize daily usage: %w", err)
		}
	}

	user.DailyUsage = usage
	return nil
}

func (s *UserStore) GetDailyUsage(userID string, usageDate time.Time) (*types.UserDailyUsage, error) {
	query := `
                SELECT user_id, usage_date, chat_requests, articles_started
                FROM user_daily_usage
                WHERE user_id = $1 AND usage_date = $2::date
        `

	row := s.db.QueryRowx(query, userID, usageDate.Format("2006-01-02"))

	var usage types.UserDailyUsage
	if err := row.Scan(&usage.UserID, &usage.UsageDate, &usage.ChatRequests, &usage.ArticlesStarted); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get daily usage: %w", err)
	}

	return &usage, nil
}

func (s *UserStore) UpsertDailyUsage(userID string, usageDate time.Time, chatDelta, articlesDelta int) (*types.UserDailyUsage, error) {
	query := `
                INSERT INTO user_daily_usage (user_id, usage_date, chat_requests, articles_started)
                VALUES ($1, $2::date, $3, $4)
                ON CONFLICT (user_id, usage_date) DO UPDATE SET
                        chat_requests = user_daily_usage.chat_requests + EXCLUDED.chat_requests,
                        articles_started = user_daily_usage.articles_started + EXCLUDED.articles_started,
                        updated_at = NOW()
                RETURNING user_id, usage_date, chat_requests, articles_started
        `

	row := s.db.QueryRowx(query, userID, usageDate.Format("2006-01-02"), chatDelta, articlesDelta)

	var usage types.UserDailyUsage
	if err := row.Scan(&usage.UserID, &usage.UsageDate, &usage.ChatRequests, &usage.ArticlesStarted); err != nil {
		return nil, fmt.Errorf("failed to upsert daily usage: %w", err)
	}

	return &usage, nil
}

func (s *UserStore) UpdateSubscription(userID string, subscription types.UserSubscription) error {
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

	if subscription.PlanTier == "" {
		return fmt.Errorf("plan tier is required")
	}

	if subscription.PlanStatus == "" {
		return fmt.Errorf("plan status is required")
	}

	_, err := s.db.Exec(query,
		subscription.PlanTier,
		subscription.PlanStatus,
		subscription.StripeCustomerID,
		subscription.StripeSubscriptionID,
		subscription.PlanRenewsAt,
		subscription.CurrentPeriodStart,
		subscription.CurrentPeriodEnd,
		userID,
	)
	if err != nil {
		return fmt.Errorf("failed to update subscription metadata: %w", err)
	}

	return nil
}

func (s *UserStore) GetUserByStripeCustomerID(customerID string) (*types.User, error) {
	query := `
                SELECT id, firebase_user_id, email, daily_token_usage, preferences_vector,
                       plan_tier, plan_status, stripe_customer_id, stripe_subscription_id,
                       plan_renews_at, current_period_start, current_period_end,
                       created_at, last_active, onboarding_completed
                FROM users
                WHERE stripe_customer_id = $1
        `

	var user types.User
	err := s.db.QueryRowx(query, customerID).StructScan(&user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by stripe customer: %w", err)
	}

	if err := s.attachDailyUsage(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserStore) GetTopics() ([]types.Topic, error) {
	query := `
		SELECT id, name, description, embedding
		FROM topics
		ORDER BY name
	`

	var topics []types.Topic
	err := s.db.Select(&topics, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get topics: %w", err)
	}

	return topics, nil
}

func (s *UserStore) SetStripeCustomerID(userID, customerID string) error {
	query := `
		UPDATE users
		SET stripe_customer_id = $1
		WHERE id = $2
	`

	_, err := s.db.Exec(query, customerID, userID)
	if err != nil {
		return fmt.Errorf("failed to update stripe customer id: %w", err)
	}

	return nil
}
