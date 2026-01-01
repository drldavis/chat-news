package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/connection"
	"github.com/drldavis/chat-news/types"
	"github.com/google/uuid"
)

// ChatService handles chat-related business logic
type ChatService struct {
	chatStore    ChatMessageStore
	articleStore ChatArticleStore
	userStore    ChatUserStore
	openaiClient ChatClient
	usageCaps    map[string]config.StripeUsageCaps
	isLocal      bool
}

// ChatClient captures the chat methods used by the service.
type ChatClient interface {
	CreateConversation(userID, articleID string) (string, error)
	ChatWithContent(conversationID, prompt string) (*connection.GenerateResponseResult, error)
	ChatWithWebSearch(conversationID, prompt string) (*connection.GenerateResponseResult, error)
}

// ChatMessageStore captures chat persistence operations.
type ChatMessageStore interface {
	GetMessagesByArticleAndUser(articleID, userID string) ([]*types.ChatMessage, error)
	CreateMessage(message *types.ChatMessage) error
}

// ChatArticleStore captures article lookups.
type ChatArticleStore interface {
	GetByID(id string) (*types.Article, error)
}

// ChatUserStore captures user lookups and usage writes.
type ChatUserStore interface {
	GetByID(id string) (*types.User, error)
	UpsertDailyUsage(userID string, usageDate time.Time, chatDelta, articlesDelta int) (*types.UserDailyUsage, error)
}

type openAIChatClient struct {
	client *connection.OpenAIClient
}

// NewOpenAIChatClient adapts the concrete OpenAI client to the ChatClient interface.
func NewOpenAIChatClient(c *connection.OpenAIClient) ChatClient {
	return &openAIChatClient{client: c}
}

func (c *openAIChatClient) CreateConversation(userID, articleID string) (string, error) {
	return c.client.CreateConversation(userID, articleID)
}

func (c *openAIChatClient) ChatWithContent(conversationID, prompt string) (*connection.GenerateResponseResult, error) {
	return c.client.ChatWithContent(conversationID, prompt)
}

func (c *openAIChatClient) ChatWithWebSearch(conversationID, prompt string) (*connection.GenerateResponseResult, error) {
	return c.client.ChatWithWebSearch(conversationID, prompt)
}

// NewChatService creates a new chat service
func NewChatService(
	chatStore ChatMessageStore,
	articleStore ChatArticleStore,
	userStore ChatUserStore,
	openaiClient ChatClient,
	usageCaps map[string]config.StripeUsageCaps,
	isLocal bool,
) *ChatService {
	return &ChatService{
		chatStore:    chatStore,
		articleStore: articleStore,
		userStore:    userStore,
		openaiClient: openaiClient,
		usageCaps:    usageCaps,
		isLocal:      isLocal,
	}
}

// ProcessChatMessage handles a user question and generates an AI response
func (s *ChatService) ProcessChatMessage(ctx context.Context, userID, articleID, message string) (*ChatMessageResponse, error) {
	// Generate message ID server-side
	messageID := uuid.New().String()

	user, err := s.userStore.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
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

	isFirstMessage := len(existingMessages) == 0

	// Check limits (skip in local mode)
	if !s.isLocal {
		if err := s.enforceDailyChatLimit(user); err != nil {
			return nil, err
		}
		if isFirstMessage {
			if err := s.enforceDailyArticleLimit(user); err != nil {
				return nil, err
			}
		}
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

	if err := s.recordDailyUsage(userID, isFirstMessage); err != nil {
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
func (s *ChatService) Shutdown() {}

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

func (s *ChatService) enforceDailyArticleLimit(user *types.User) error {
	caps, ok := s.lookupUsageCaps(user.PlanTier)
	if !ok {
		return fmt.Errorf("usage caps not configured for plan tier %s", user.PlanTier)
	}

	if user.DailyUsage == nil {
		return fmt.Errorf("daily usage not available for user %s", user.ID)
	}

	if user.DailyUsage.ArticlesStarted >= caps.ArticlesPerDay {
		return fmt.Errorf("daily article limit reached: maximum %d articles per day for your plan", caps.ArticlesPerDay)
	}

	return nil
}

func (s *ChatService) enforceDailyChatLimit(user *types.User) error {
	caps, ok := s.lookupUsageCaps(user.PlanTier)
	if !ok {
		return fmt.Errorf("usage caps not configured for plan tier %s", user.PlanTier)
	}

	if user.DailyUsage == nil {
		return fmt.Errorf("daily usage not available for user %s", user.ID)
	}

	if user.DailyUsage.ChatRequests >= caps.ChatRequestsPerDay {
		return fmt.Errorf("daily chat limit reached: maximum %d chat requests per day for your plan", caps.ChatRequestsPerDay)
	}

	return nil
}

func (s *ChatService) lookupUsageCaps(planTier string) (config.StripeUsageCaps, bool) {
	if caps, ok := s.usageCaps[planTier]; ok {
		return caps, true
	}

	if planTier == "pro" {
		if caps, ok := s.usageCaps["paid"]; ok {
			return caps, true
		}
	}

	return config.StripeUsageCaps{}, false
}
