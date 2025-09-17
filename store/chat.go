package store

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/drldavis/chat-news/types"
)

// ChatStore handles database operations for chat messages
type ChatStore struct {
	db *sqlx.DB
}

// NewChatStore creates a new chat store
func NewChatStore(db *sqlx.DB) *ChatStore {
	return &ChatStore{db: db}
}

// CreateMessage stores a new chat message
func (s *ChatStore) CreateMessage(message *types.ChatMessage) error {
	query := `
		INSERT INTO chat_messages (id, user_id, article_id, role, content, conversation_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := s.db.Exec(
		query,
		message.ID,
		message.UserID,
		message.ArticleID,
		message.Role,
		message.Content,
		message.ConversationID,
		message.CreatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create chat message: %w", err)
	}
	
	return nil
}

// GetMessagesByArticleAndUser retrieves chat messages for a specific article and user
func (s *ChatStore) GetMessagesByArticleAndUser(articleID, userID string) ([]*types.ChatMessage, error) {
	query := `
		SELECT id, user_id, article_id, role, content, conversation_id, created_at
		FROM chat_messages
		WHERE article_id = $1 AND user_id = $2
		ORDER BY created_at ASC
	`
	
	var messages []*types.ChatMessage
	err := s.db.Select(&messages, query, articleID, userID)
	
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get chat messages: %w", err)
	}
	
	return messages, nil
}

// GetRecentMessages retrieves recent messages for an article (for context)
func (s *ChatStore) GetRecentMessages(articleID string, limit int) ([]*types.ChatMessage, error) {
	query := `
		SELECT id, user_id, article_id, role, content, conversation_id, created_at
		FROM chat_messages
		WHERE article_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	
	var messages []*types.ChatMessage
	err := s.db.Select(&messages, query, articleID, limit)
	
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get recent chat messages: %w", err)
	}
	
	// Reverse to get chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	
	return messages, nil
}

// DeleteMessagesByUser deletes all messages for a user (for privacy/GDPR)
func (s *ChatStore) DeleteMessagesByUser(userID string) error {
	query := `DELETE FROM chat_messages WHERE user_id = $1`
	
	_, err := s.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user messages: %w", err)
	}
	
	return nil
}