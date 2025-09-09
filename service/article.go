package service

import (
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/drldavis/chat-news/connection"
	"github.com/drldavis/chat-news/store"
	"github.com/drldavis/chat-news/types"
)

const (
	// Ingestion configuration
	DefaultIngestLimit     = 200
	MaxConcurrentProcesses = 8

	// Feed pagination limits
	DefaultFeedLimit = 10
	MaxFeedLimit     = 50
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
		limit = DefaultIngestLimit
	}

	log.Printf("Starting article ingestion for %d articles", limit)

	// Fetch top stories from HackerNews
	stories, err := s.hackerNewsClient.GetTopStories(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch HackerNews stories: %w", err)
	}

	log.Printf("Fetched %d stories from HackerNews", len(stories))

	// Create thread-safe response with mutexes
	response := &safeIngestResponse{
		ProcessedArticles: len(stories),
		errors:            make([]string, 0),
	}

	// Process stories concurrently with rate limiting
	maxConcurrent := MaxConcurrentProcesses
	semaphore := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	for _, story := range stories {
		wg.Add(1)
		go func(story *connection.HNStory) {
			defer wg.Done()
			semaphore <- struct{}{} // Acquire
			defer func() { <-semaphore }() // Release

			err := s.processStoryThreadSafe(story, response)
			if err != nil {
				errMsg := fmt.Sprintf("Error processing story %d: %v", story.ID, err)
				log.Print(errMsg)
				response.addError(errMsg)
			}
		}(story)
	}

	// Wait for all processing to complete
	wg.Wait()

	log.Printf("Ingestion complete: %d new, %d skipped, %d errors",
		response.getNewArticles(), response.getSkippedArticles(), len(response.getErrors()))

	// Convert back to regular response
	finalResponse := &types.IngestResponse{
		ProcessedArticles: response.ProcessedArticles,
		NewArticles:      response.getNewArticles(),
		UpdatedArticles:  0, // We don't update existing articles, only skip them
		SkippedArticles:  response.getSkippedArticles(),
		Errors:          response.getErrors(),
	}

	return finalResponse, nil
}

// safeIngestResponse provides thread-safe counters for concurrent processing
type safeIngestResponse struct {
	ProcessedArticles int
	newArticles      int
	skippedArticles  int
	errors           []string
	mu               sync.Mutex
}

func (r *safeIngestResponse) incrementNew() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.newArticles++
}

func (r *safeIngestResponse) incrementSkipped() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skippedArticles++
}

func (r *safeIngestResponse) addError(err string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errors = append(r.errors, err)
}

func (r *safeIngestResponse) getNewArticles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.newArticles
}

func (r *safeIngestResponse) getSkippedArticles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.skippedArticles
}

func (r *safeIngestResponse) getErrors() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	errorsCopy := make([]string, len(r.errors))
	copy(errorsCopy, r.errors)
	return errorsCopy
}

// processStoryThreadSafe handles the complete processing pipeline for a single story (thread-safe version)
func (s *ArticleService) processStoryThreadSafe(story *connection.HNStory, response *safeIngestResponse) error {
	externalID := strconv.Itoa(story.ID)

	// Check if article already exists
	existingArticle, err := s.articleStore.GetByExternalID(externalID)
	if err != nil {
		return fmt.Errorf("failed to check existing article: %w", err)
	}

	if existingArticle != nil {
		// Article already exists, skip processing
		response.incrementSkipped()
		return nil
	}

	// Extract content from the web URL using OpenAI's web search
	content, err := s.openaiClient.ExtractWebContent(story.URL)
	if err != nil {
		log.Printf("Failed to extract content for %s: %v", story.URL, err)
		// Skip article if content extraction fails
		response.incrementSkipped()
		return nil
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

	contentVector := types.Vector(embeddings[0])
	analysisVector := types.Vector(embeddings[1])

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
	response.incrementNew()

	return nil
}

// GetUserFeed returns personalized articles for a user
func (s *ArticleService) GetUserFeed(userID string, limit, offset int) (*types.FeedResponse, error) {
	if limit <= 0 || limit > MaxFeedLimit {
		limit = DefaultFeedLimit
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
		// Convert float32 user vector to Vector for similarity search
		userVector := make(types.Vector, len(user.PreferencesVector))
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

// GetTopDailyArticles returns the top articles from the last 24 hours for unauthenticated users
func (s *ArticleService) GetTopDailyArticles(limit, offset int) (*types.FeedResponse, error) {
	if limit <= 0 || limit > MaxFeedLimit {
		limit = DefaultFeedLimit
	}
	if offset < 0 {
		offset = 0
	}

	articles, total, err := s.articleStore.GetTopDailyArticles(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get top daily articles: %w", err)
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
