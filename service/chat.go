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
	userStore    *store.UserStore
	openaiClient *connection.OpenAIClient
	rateLimiter  *ChatRateLimiter
	isLocal      bool
}

// NewChatService creates a new chat service
func NewChatService(
	chatStore *store.ChatStore,
	articleStore *store.ArticleStore,
	userStore *store.UserStore,
	openaiClient *connection.OpenAIClient,
	isLocal bool,
) *ChatService {
	return &ChatService{
		chatStore:    chatStore,
		articleStore: articleStore,
		userStore:    userStore,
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
func (s *ChatService) ProcessChatMessage(ctx context.Context, userID, articleID, message string) (*ChatMessageResponse, error) {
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

	// Check if conversation exists for this user/article pair
	existingMessages, err := s.chatStore.GetMessagesByArticleAndUser(articleID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing conversation: %w", err)
	}

	var conversationID string
	if len(existingMessages) == 0 {
		// First message - create new empty conversation
		conversationID, err = s.openaiClient.CreateConversation(userID, articleID)
		if err != nil {
			return nil, fmt.Errorf("failed to create conversation: %w", err)
		}
		slog.Info("Created new conversation", "conversation_id", conversationID, "user_id", userID, "article_id", articleID)
	} else {
		// Use existing conversation ID from previous messages
		conversationID = existingMessages[0].ConversationID
		if conversationID == "" {
			return nil, fmt.Errorf("existing messages missing conversation ID")
		}
		slog.Debug("Using existing conversation", "conversation_id", conversationID, "user_id", userID, "article_id", articleID)
	}

	// Store user message
	userMessage := &types.ChatMessage{
		ID:             uuid.New().String(),
		UserID:         userID,
		ArticleID:      articleID,
		Role:           "user",
		Content:        message,
		ConversationID: conversationID,
		CreatedAt:      time.Now(),
	}

	if err := s.chatStore.CreateMessage(userMessage); err != nil {
		slog.Error("Failed to store user message", "error", err)
		return nil, fmt.Errorf("failed to store user message: %w", err)
	}

	// Generate OpenAI response using the conversation (first or subsequent message)
	var response *connection.GenerateResponseResult

	if article.Content != "" {
		// Use content-based method for articles with extracted content
		prompt := s.buildChatPromptWithContent(article, message)
		response, err = s.openaiClient.ChatWithContent(conversationID, prompt)
		slog.Debug("Using stored content for chat response", "article_id", articleID, "content_length", len(article.Content))
	} else {
		// Fallback to web search when content extraction failed or content is empty
		prompt := s.buildChatPromptWithWebSearch(article, message)
		response, err = s.openaiClient.ChatWithWebSearch(conversationID, prompt)
		slog.Info("Using web search fallback for chat response", "article_id", articleID, "url", article.URL)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to generate AI response: %w", err)
	}

	// Store assistant message
	assistantMessage := &types.ChatMessage{
		ID:             uuid.New().String(),
		UserID:         userID,
		ArticleID:      articleID,
		Role:           "assistant",
		Content:        response.Content,
		ConversationID: response.ConversationID, // Store OpenAI conversation ID
		CreatedAt:      time.Now(),
	}

	if err := s.chatStore.CreateMessage(assistantMessage); err != nil {
		slog.Error("Failed to store assistant message", "error", err)
		return nil, fmt.Errorf("failed to store assistant message: %w", err)
	}

	if err := s.recordDailyUsage(userID, len(existingMessages) == 0); err != nil {
		slog.Error("Failed to record chat usage", "error", err)
		return nil, fmt.Errorf("failed to record usage: %w", err)
	}

	return &ChatMessageResponse{
		MessageID:      messageID,
		Content:        response.Content,
		ConversationID: response.ConversationID, // Use OpenAI conversation ID
	}, nil
}

// ChatMessageResponse represents a response to a chat message
type ChatMessageResponse struct {
	MessageID      string `json:"message_id"`
	Content        string `json:"content"`
	ConversationID string `json:"conversation_id"` // OpenAI conversation ID for threading
}

// buildChatPromptWithContent creates the prompt for OpenAI using stored article content
// Precondition: article.Content must not be empty (caller ensures this)
func (s *ChatService) buildChatPromptWithContent(article *types.Article, userMessage string) string {
	contentSection := fmt.Sprintf(`
Full Article Content:
%s`, article.Content)

	basePrompt := `You are an AI assistant helping users discuss and understand a specific news article. Your role is to:

1. Answer questions about the provided article content accurately and thoughtfully
2. Provide additional context or explanations when helpful
3. Draw connections to related topics or implications
4. Maintain focus on the article being discussed
5. Be conversational and engaging while remaining informative

Article Information:
- Title: %s
- URL: %s
- Summary: %s%s

Instructions:
- Base your responses on the provided article content
- If the article does not contain the answer to a question, say "The article does not provide that information."
- If the question is unrelated to the article, politely explain that you can only discuss the provided article
- Keep your responses concise and relevant

User Question: %s`

	prompt := fmt.Sprintf(basePrompt, article.Title, article.URL, article.Summary, contentSection, userMessage)

	return prompt
}

// buildChatPromptWithWebSearch creates the prompt for OpenAI using web search to access the article
func (s *ChatService) buildChatPromptWithWebSearch(article *types.Article, userMessage string) string {
	basePrompt := `You are an AI assistant helping users discuss and understand a specific news article. Your role is to:

1. First, access and read the article at the provided URL using web search
2. Answer questions about the article content accurately and thoughtfully  
3. Provide additional context or explanations when helpful
4. Draw connections to related topics or implications
5. Maintain focus on the article being discussed
6. Be conversational and engaging while remaining informative

Article Information:
- Title: %s
- URL: %s
- Summary: %s

Instructions:
- Use web search to access the full article content at the provided URL
- Base your responses on the complete article content you retrieve
- If you cannot access the article, base your response on the provided summary
- If the question is unrelated to the article, politely explain that you can only discuss the provided article
- Keep your responses concise and relevant

User Question: %s`

	prompt := fmt.Sprintf(basePrompt, article.Title, article.URL, article.Summary, userMessage)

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

func (s *ChatService) recordDailyUsage(userID string, isFirstMessage bool) error {
	now := time.Now().UTC()
	chatDelta := 1
	articlesDelta := 0
	if isFirstMessage {
		articlesDelta = 1
	}

	_, err := s.userStore.UpsertDailyUsage(userID, now, chatDelta, articlesDelta)
	return err
}
