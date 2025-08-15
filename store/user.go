package store

import (
	"fmt"

	"github.com/drldavis/chat-news/types"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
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
		RETURNING id, firebase_user_id, email, daily_token_usage, created_at, last_active, onboarding_completed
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
	
	return &newUser, nil
}

func (s *UserStore) GetUserByFirebaseID(firebaseUserID string) (*types.User, error) {
	query := `
		SELECT id, firebase_user_id, email, daily_token_usage, preferences_vector, 
		       created_at, last_active, onboarding_completed
		FROM users 
		WHERE firebase_user_id = $1
	`
	
	var user types.User
	var preferencesVector pq.Float32Array
	
	err := s.db.QueryRowx(query, firebaseUserID).Scan(
		&user.ID,
		&user.FirebaseUserID,
		&user.Email,
		&user.DailyTokenUsage,
		&preferencesVector,
		&user.CreatedAt,
		&user.LastActive,
		&user.OnboardingCompleted,
	)
	
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	user.PreferencesVector = []float32(preferencesVector)
	return &user, nil
}

func (s *UserStore) UpdatePreferences(userID string, preferences []float32) error {
	query := `
		UPDATE users 
		SET preferences_vector = $1, last_active = NOW()
		WHERE id = $2
	`
	
	_, err := s.db.Exec(query, pq.Float32Array(preferences), userID)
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
		       created_at, last_active, onboarding_completed
		FROM users 
		WHERE id = $1
	`
	
	var user types.User
	var preferencesVector pq.Float32Array
	
	err := s.db.QueryRowx(query, userID).Scan(
		&user.ID,
		&user.FirebaseUserID,
		&user.Email,
		&user.DailyTokenUsage,
		&preferencesVector,
		&user.CreatedAt,
		&user.LastActive,
		&user.OnboardingCompleted,
	)
	
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	user.PreferencesVector = []float32(preferencesVector)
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