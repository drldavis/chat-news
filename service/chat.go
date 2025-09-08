package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/drldavis/chat-news/connection"
	"github.com/drldavis/chat-news/store"
	"github.com/drldavis/chat-news/types"
	"github.com/google/uuid"
)

// ChatService handles chat-related business logic
type ChatService struct {
	chatStore    *store.ChatStore
	articleStore *store.ArticleStore
	openaiClient *connection.OpenAIClient
	rateLimiter  *ChatRateLimiter
	isLocal      bool
}

// NewChatService creates a new chat service
func NewChatService(
	chatStore *store.ChatStore,
	articleStore *store.ArticleStore,
	openaiClient *connection.OpenAIClient,
	isLocal bool,
) *ChatService {
	return &ChatService{
		chatStore:    chatStore,
		articleStore: articleStore,
		openaiClient: openaiClient,
		rateLimiter:  NewChatRateLimiter(),
		isLocal:      isLocal,
	}
}

// ChatRateLimiter implements in-memory sliding window rate limiting
type ChatRateLimiter struct {
	userRequests map[string][]time.Time
	mu           sync.RWMutex
	shutdown     chan struct{}
}

// NewChatRateLimiter creates a new rate limiter
func NewChatRateLimiter() *ChatRateLimiter {
	limiter := &ChatRateLimiter{
		userRequests: make(map[string][]time.Time),
		shutdown:     make(chan struct{}),
	}

	// Start cleanup goroutine to prevent memory leaks
	go limiter.cleanup()

	return limiter
}

// IsAllowed checks if user can make a chat request (20 requests per hour)
func (rl *ChatRateLimiter) IsAllowed(userID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	hourAgo := now.Add(-time.Hour)

	// Get user's request timestamps
	requests := rl.userRequests[userID]

	// Filter out requests older than 1 hour
	validRequests := make([]time.Time, 0, len(requests))
	for _, reqTime := range requests {
		if reqTime.After(hourAgo) {
			validRequests = append(validRequests, reqTime)
		}
	}

	// Check if under limit (20 requests per hour for development, 3 for production)
	maxRequests := 20 // More generous limit for development testing
	if len(validRequests) >= maxRequests {
		return false
	}

	// Add current request
	validRequests = append(validRequests, now)
	rl.userRequests[userID] = validRequests

	return true
}

// cleanup removes old entries to prevent memory leaks
func (rl *ChatRateLimiter) cleanup() {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.mu.Lock()
			now := time.Now()
			hourAgo := now.Add(-time.Hour)

			for userID, requests := range rl.userRequests {
				validRequests := make([]time.Time, 0, len(requests))
				for _, reqTime := range requests {
					if reqTime.After(hourAgo) {
						validRequests = append(validRequests, reqTime)
					}
				}

				if len(validRequests) == 0 {
					delete(rl.userRequests, userID)
				} else {
					rl.userRequests[userID] = validRequests
				}
			}
			rl.mu.Unlock()

		case <-rl.shutdown:
			return
		}
	}
}

// Shutdown gracefully shuts down the rate limiter cleanup goroutine
func (rl *ChatRateLimiter) Shutdown() {
	close(rl.shutdown)
}

// ProcessChatMessage handles a user question and generates an AI response
func (s *ChatService) ProcessChatMessage(ctx context.Context, userID, articleID, message, previousResponseID string) (*ChatMessageResponse, error) {
	// Generate message ID server-side
	messageID := uuid.New().String()

	// Check rate limits (skip in local mode)
	if !s.isLocal && !s.rateLimiter.IsAllowed(userID) {
		return nil, fmt.Errorf("rate limit exceeded: maximum 20 chat requests per hour")
	}

	// Validate article exists
	article, err := s.articleStore.GetByID(articleID)
	if err != nil {
		return nil, fmt.Errorf("article not found: %w", err)
	}

	// Store user message
	userMessage := &types.ChatMessage{
		ID:        uuid.New().String(),
		UserID:    userID,
		ArticleID: articleID,
		Role:      "user",
		Content:   message,
		CreatedAt: time.Now(),
	}

	if err := s.chatStore.CreateMessage(userMessage); err != nil {
		slog.Error("Failed to store user message", "error", err)
		return nil, fmt.Errorf("failed to store user message: %w", err)
	}

	// Create OpenAI request using web search approach from specs
	prompt := s.buildChatPrompt(article, message, previousResponseID)

	// Make OpenAI request (non-streaming for now - will add streaming later)
	response, err := s.openaiClient.GenerateResponse(prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate AI response: %w", err)
	}

	// Store assistant message
	assistantMessage := &types.ChatMessage{
		ID:        uuid.New().String(),
		UserID:    userID,
		ArticleID: articleID,
		Role:      "assistant",
		Content:   response.Content,
		CreatedAt: time.Now(),
	}

	if err := s.chatStore.CreateMessage(assistantMessage); err != nil {
		slog.Error("Failed to store assistant message", "error", err)
		return nil, fmt.Errorf("failed to store assistant message: %w", err)
	}

	return &ChatMessageResponse{
		MessageID:  messageID,
		Content:    response.Content,
		ResponseID: response.ResponseID, // Use actual OpenAI response ID
	}, nil
}

// ChatMessageResponse represents a response to a chat message
type ChatMessageResponse struct {
	MessageID  string `json:"message_id"`
	Content    string `json:"content"`
	ResponseID string `json:"response_id"` // OpenAI response ID for conversation threading
}

// buildChatPrompt creates the prompt for OpenAI using the web search strategy from specs
func (s *ChatService) buildChatPrompt(article *types.Article, userMessage, previousResponseID string) string {
	basePrompt := `You are an AI assistant helping users discuss and understand a specific news article. Your role is to:

1. First, access and read the article at the provided URL using web search
2. Answer questions about the article content accurately and thoughtfully  
3. Provide additional context or explanations when helpful
4. Draw connections to related topics or implications
5. Maintain focus on the article being discussed
6. Be conversational and engaging while remaining informative

Article to discuss:
- Title: %s
- URL: %s
- Summary: %s

Notes:
- Always refer to the article content when answering questions
- If the article does not contain the answer, say "The article does not provide that information."
- If the question is unrelated to the article, politely explain that you can only discuss the provided article.
- Keep your responses concise and relevant.

User Question: %s

Please read the article at the provided URL and then provide a helpful response.`

	prompt := fmt.Sprintf(basePrompt, article.Title, article.URL, article.Summary, userMessage)

	// TODO: Add previous_response_id support when OpenAI client supports it
	if previousResponseID != "" {
		prompt += fmt.Sprintf("\n\nPrevious conversation context (response ID: %s)", previousResponseID)
	}

	return prompt
}

// GetChatHistory retrieves chat history for an article
func (s *ChatService) GetChatHistory(userID, articleID string) ([]*types.ChatMessage, error) {
	return s.chatStore.GetMessagesByArticleAndUser(articleID, userID)
}

// Shutdown gracefully shuts down the chat service resources
func (s *ChatService) Shutdown() {
	s.rateLimiter.Shutdown()
}
