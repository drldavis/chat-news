package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/connection"
	"github.com/drldavis/chat-news/types"
)

type fakeChatStore struct {
	existing []*types.ChatMessage
	created  []*types.ChatMessage
}

func (f *fakeChatStore) GetMessagesByArticleAndUser(articleID, userID string) ([]*types.ChatMessage, error) {
	return f.existing, nil
}

func (f *fakeChatStore) CreateMessage(msg *types.ChatMessage) error {
	f.created = append(f.created, msg)
	return nil
}

type fakeArticleStore struct {
	article *types.Article
	err     error
}

func (f *fakeArticleStore) GetByID(id string) (*types.Article, error) {
	return f.article, f.err
}

type fakeUserStore struct {
	user        *types.User
	upsertCalls []struct {
		chatDelta     int
		articlesDelta int
	}
}

func (f *fakeUserStore) GetByID(id string) (*types.User, error) {
	return f.user, nil
}

func (f *fakeUserStore) UpsertDailyUsage(userID string, usageDate time.Time, chatDelta, articlesDelta int) (*types.UserDailyUsage, error) {
	f.upsertCalls = append(f.upsertCalls, struct {
		chatDelta     int
		articlesDelta int
	}{chatDelta: chatDelta, articlesDelta: articlesDelta})

	if f.user == nil || f.user.DailyUsage == nil {
		return nil, errors.New("user or daily usage not initialized")
	}

	f.user.DailyUsage.ChatRequests += chatDelta
	f.user.DailyUsage.ArticlesStarted += articlesDelta
	return f.user.DailyUsage, nil
}

type fakeChatClient struct {
	conversationID string
	response       *connection.GenerateResponseResult
}

func (f *fakeChatClient) CreateConversation(userID, articleID string) (string, error) {
	return f.conversationID, nil
}

func (f *fakeChatClient) ChatWithContent(conversationID, prompt string) (*connection.GenerateResponseResult, error) {
	return f.response, nil
}

func (f *fakeChatClient) ChatWithWebSearch(conversationID, prompt string) (*connection.GenerateResponseResult, error) {
	return f.response, nil
}

func TestProcessChatMessage_HappyPath(t *testing.T) {
	now := time.Now()
	user := &types.User{
		ID:       "user-1",
		PlanTier: "free",
		DailyUsage: &types.UserDailyUsage{
			UserID:          "user-1",
			UsageDate:       now,
			ChatRequests:    0,
			ArticlesStarted: 0,
		},
	}

	chatStore := &fakeChatStore{}
	articleStore := &fakeArticleStore{
		article: &types.Article{
			ID:      "article-1",
			Title:   "Test Article",
			URL:     "http://example.com",
			Content: "Full content",
			Summary: "Summary",
		},
	}
	userStore := &fakeUserStore{user: user}
	openai := &fakeChatClient{
		conversationID: "conv-123",
		response: &connection.GenerateResponseResult{
			Content:        "assistant reply",
			ConversationID: "conv-123",
		},
	}

	caps := map[string]config.StripeUsageCaps{
		"free": {ArticlesPerDay: 1, ChatRequestsPerDay: 2},
	}

	svc := NewChatService(chatStore, articleStore, userStore, openai, caps, false)

	resp, err := svc.ProcessChatMessage(context.Background(), user.ID, articleStore.article.ID, "Hello?")
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}

	if resp.Content != "assistant reply" {
		t.Fatalf("unexpected response content: %s", resp.Content)
	}
	if len(chatStore.created) != 2 {
		t.Fatalf("expected 2 messages stored (user + assistant), got %d", len(chatStore.created))
	}
	if len(userStore.upsertCalls) != 1 {
		t.Fatalf("expected usage upsert to be called once, got %d", len(userStore.upsertCalls))
	}
	lastUpsert := userStore.upsertCalls[0]
	if lastUpsert.chatDelta != 1 || lastUpsert.articlesDelta != 1 {
		t.Fatalf("unexpected deltas: chat=%d articles=%d", lastUpsert.chatDelta, lastUpsert.articlesDelta)
	}
	if user.DailyUsage.ChatRequests != 1 || user.DailyUsage.ArticlesStarted != 1 {
		t.Fatalf("usage not incremented; got chats=%d articles=%d", user.DailyUsage.ChatRequests, user.DailyUsage.ArticlesStarted)
	}
}

func TestProcessChatMessage_DailyChatLimitExceeded(t *testing.T) {
	now := time.Now()
	user := &types.User{
		ID:       "user-1",
		PlanTier: "free",
		DailyUsage: &types.UserDailyUsage{
			UserID:          "user-1",
			UsageDate:       now,
			ChatRequests:    5,
			ArticlesStarted: 0,
		},
	}

	chatStore := &fakeChatStore{}
	articleStore := &fakeArticleStore{
		article: &types.Article{
			ID:      "article-1",
			Title:   "Test Article",
			URL:     "http://example.com",
			Content: "Full content",
			Summary: "Summary",
		},
	}
	userStore := &fakeUserStore{user: user}
	openai := &fakeChatClient{
		conversationID: "conv-123",
		response: &connection.GenerateResponseResult{
			Content:        "assistant reply",
			ConversationID: "conv-123",
		},
	}

	caps := map[string]config.StripeUsageCaps{
		"free": {ArticlesPerDay: 3, ChatRequestsPerDay: 5},
	}

	svc := NewChatService(chatStore, articleStore, userStore, openai, caps, false)

	_, err := svc.ProcessChatMessage(context.Background(), user.ID, articleStore.article.ID, "Hello?")
	if err == nil {
		t.Fatal("expected limit error, got nil")
	}
	if len(chatStore.created) != 0 {
		t.Fatalf("expected no messages stored when limit exceeded, got %d", len(chatStore.created))
	}
	if len(userStore.upsertCalls) != 0 {
		t.Fatalf("expected no usage upsert when limit exceeded, got %d", len(userStore.upsertCalls))
	}
}

func TestProcessChatMessage_DailyArticleLimitExceeded(t *testing.T) {
	now := time.Now()
	user := &types.User{
		ID:       "user-1",
		PlanTier: "free",
		DailyUsage: &types.UserDailyUsage{
			UserID:          "user-1",
			UsageDate:       now,
			ChatRequests:    0,
			ArticlesStarted: 2,
		},
	}

	chatStore := &fakeChatStore{}
	articleStore := &fakeArticleStore{
		article: &types.Article{
			ID:      "article-1",
			Title:   "Test Article",
			URL:     "http://example.com",
			Content: "Full content",
			Summary: "Summary",
		},
	}
	userStore := &fakeUserStore{user: user}
	openai := &fakeChatClient{
		conversationID: "conv-123",
		response: &connection.GenerateResponseResult{
			Content:        "assistant reply",
			ConversationID: "conv-123",
		},
	}

	caps := map[string]config.StripeUsageCaps{
		"free": {ArticlesPerDay: 2, ChatRequestsPerDay: 10},
	}

	svc := NewChatService(chatStore, articleStore, userStore, openai, caps, false)

	_, err := svc.ProcessChatMessage(context.Background(), user.ID, articleStore.article.ID, "Hello?")
	if err == nil {
		t.Fatal("expected article limit error, got nil")
	}
	if len(chatStore.created) != 0 {
		t.Fatalf("expected no messages stored when article limit exceeded, got %d", len(chatStore.created))
	}
	if len(userStore.upsertCalls) != 0 {
		t.Fatalf("expected no usage upsert when article limit exceeded, got %d", len(userStore.upsertCalls))
	}
}
