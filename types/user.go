package types

import (
	"time"
)

type User struct {
	ID                     string    `json:"id" db:"id"`
	FirebaseUserID         string    `json:"firebase_user_id" db:"firebase_user_id"`
	Email                  string    `json:"email" db:"email"`
	DailyTokenUsage        int       `json:"daily_token_usage" db:"daily_token_usage"`
	PreferencesVector      []float32 `json:"preferences_vector" db:"preferences_vector"`
	CreatedAt              time.Time `json:"created_at" db:"created_at"`
	LastActive             time.Time `json:"last_active" db:"last_active"`
	OnboardingCompleted    bool      `json:"onboarding_completed" db:"onboarding_completed"`
}

type CreateUserRequest struct {
	FirebaseUserID string `json:"firebase_user_id" db:"firebase_user_id"`
	Email          string `json:"email" db:"email"`
}

type UpdatePreferencesRequest struct {
	PreferencesVector []float32 `json:"preferences_vector"`
}

type Topic struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Embedding   []float32 `json:"embedding" db:"embedding"`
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