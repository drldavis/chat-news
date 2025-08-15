package service

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/drldavis/chat-news/connection"
	"github.com/drldavis/chat-news/store"
	"github.com/drldavis/chat-news/types"
)

type ArticleService struct {
	articleStore     *store.ArticleStore
	userStore        *store.UserStore
	hackerNewsClient *connection.HackerNewsClient
	openaiClient     *connection.OpenAIClient
}

func NewArticleService(
	articleStore *store.ArticleStore,
	userStore *store.UserStore,
	hackerNewsClient *connection.HackerNewsClient,
	openaiClient *connection.OpenAIClient,
) *ArticleService {
	return &ArticleService{
		articleStore:     articleStore,
		userStore:        userStore,
		hackerNewsClient: hackerNewsClient,
		openaiClient:     openaiClient,
	}
}

// IngestArticles fetches and processes articles from HackerNews
func (s *ArticleService) IngestArticles(limit int) (*types.IngestResponse, error) {
	if limit <= 0 {
		limit = 200
	}

	log.Printf("Starting article ingestion for %d articles", limit)

	// Fetch top stories from HackerNews
	stories, err := s.hackerNewsClient.GetTopStories(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch HackerNews stories: %w", err)
	}

	log.Printf("Fetched %d stories from HackerNews", len(stories))

	response := &types.IngestResponse{
		ProcessedArticles: len(stories),
		Errors:            make([]string, 0),
	}

	// Process each story
	for _, story := range stories {
		err := s.processStory(story, response)
		if err != nil {
			errMsg := fmt.Sprintf("Error processing story %d: %v", story.ID, err)
			log.Print(errMsg)
			response.Errors = append(response.Errors, errMsg)
		}
	}

	log.Printf("Ingestion complete: %d new, %d updated, %d skipped, %d errors",
		response.NewArticles, response.UpdatedArticles, response.SkippedArticles, len(response.Errors))

	return response, nil
}

// processStory handles the complete processing pipeline for a single story
func (s *ArticleService) processStory(story *connection.HNStory, response *types.IngestResponse) error {
	externalID := strconv.Itoa(story.ID)

	// Check if article already exists
	existingArticle, err := s.articleStore.GetByExternalID(externalID)
	if err != nil {
		return fmt.Errorf("failed to check existing article: %w", err)
	}

	if existingArticle != nil {
		// Article already exists, skip processing
		response.SkippedArticles++
		return nil
	}

	// Extract content from the web URL using OpenAI's web search
	content, err := s.openaiClient.ExtractWebContent(story.URL)
	if err != nil {
		log.Printf("Failed to extract content for %s: %v", story.URL, err)
		// Fallback to title if content extraction fails
		content = story.Title
	}

	// Generate LLM analysis
	analysis, err := s.openaiClient.AnalyzeArticle(story.Title, content)
	if err != nil {
		return fmt.Errorf("failed to analyze article: %w", err)
	}

	// Generate summary
	summary, err := s.openaiClient.GenerateSummary(story.Title, content, analysis)
	if err != nil {
		return fmt.Errorf("failed to generate summary: %w", err)
	}

	// Generate embeddings for content and analysis
	embeddings, err := s.openaiClient.GetEmbeddings([]string{content, analysis})
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	contentVector := embeddings[0]
	analysisVector := embeddings[1]

	// Create article request
	articleReq := types.CreateArticleRequest{
		ExternalID:     externalID,
		Title:          story.Title,
		URL:            story.URL,
		Content:        content,
		Summary:        summary,
		Analysis:       analysis,
		Score:          story.Score,
		Author:         story.By,
		PublishedAt:    time.Unix(story.Time, 0),
		ContentVector:  contentVector,
		AnalysisVector: analysisVector,
	}

	// Create new article
	_, err = s.articleStore.Create(articleReq)
	if err != nil {
		return fmt.Errorf("failed to create article: %w", err)
	}
	response.NewArticles++

	return nil
}

// GetUserFeed returns personalized articles for a user
func (s *ArticleService) GetUserFeed(userID string, limit, offset int) (*types.FeedResponse, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	// Get user to check if they have preference vector
	user, err := s.userStore.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	var articles []types.Article
	var total int

	if user != nil && len(user.PreferencesVector) > 0 {
		// Convert float32 user vector to float64 for similarity search
		userVector := make([]float64, len(user.PreferencesVector))
		for i, v := range user.PreferencesVector {
			userVector[i] = float64(v)
		}

		// Use personalized recommendations based on user vector
		articles, total, err = s.articleStore.GetSimilarArticles(userVector, limit, offset)
	} else {
		// Fall back to recent articles for new users
		articles, total, err = s.articleStore.GetRecentArticles(limit, offset)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get articles: %w", err)
	}

	hasMore := offset+len(articles) < total

	return &types.FeedResponse{
		Articles: articles,
		Total:    total,
		Offset:   offset,
		Limit:    limit,
		HasMore:  hasMore,
	}, nil
}

// CleanupOldArticles removes articles older than specified duration
func (s *ArticleService) CleanupOldArticles(olderThan time.Duration) (int, error) {
	return s.articleStore.DeleteOldArticles(olderThan)
}
