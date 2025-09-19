package store

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/drldavis/chat-news/types"
)

type ArticleStore struct {
	db *sqlx.DB
}

func NewArticleStore(db *sqlx.DB) *ArticleStore {
	return &ArticleStore{db: db}
}

// vectorToString converts a Vector to pgvector format
func vectorToString(vector types.Vector) string {
	strs := make([]string, len(vector))
	for i, v := range vector {
		strs[i] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return "[" + strings.Join(strs, ",") + "]"
}

// GetByID gets an article by its internal ID
func (s *ArticleStore) GetByID(id string) (*types.Article, error) {
	var article types.Article
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		WHERE id = $1
	`
	
	err := s.db.Get(&article, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("article not found")
		}
		return nil, fmt.Errorf("failed to get article by id %s: %w", id, err)
	}
	
	return &article, nil
}

// GetByExternalID gets an article by its external ID (e.g., HackerNews ID)
func (s *ArticleStore) GetByExternalID(externalID string) (*types.Article, error) {
	var article types.Article
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		WHERE external_id = $1
	`
	
	err := s.db.Get(&article, query, externalID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Article not found
		}
		return nil, fmt.Errorf("failed to get article by external_id %s: %w", externalID, err)
	}
	
	return &article, nil
}

// Create inserts a new article
func (s *ArticleStore) Create(req types.CreateArticleRequest) (*types.Article, error) {
	query := `
		INSERT INTO articles (external_id, title, url, content, summary, analysis, score, author, 
		                     published_at, content_vector, analysis_vector, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	
	var article types.Article
	err := s.db.QueryRow(query,
		req.ExternalID,
		req.Title,
		req.URL,
		req.Content,
		req.Summary,
		req.Analysis,
		req.Score,
		req.Author,
		req.PublishedAt,
		vectorToString(req.ContentVector),
		vectorToString(req.AnalysisVector),
	).Scan(&article.ID, &article.CreatedAt, &article.UpdatedAt)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create article: %w", err)
	}
	
	// Copy the request data to the returned article
	article.ExternalID = req.ExternalID
	article.Title = req.Title
	article.URL = req.URL
	article.Content = req.Content
	article.Summary = req.Summary
	article.Analysis = req.Analysis
	article.Score = req.Score
	article.Author = req.Author
	article.PublishedAt = req.PublishedAt
	article.ContentVector = req.ContentVector
	article.AnalysisVector = req.AnalysisVector
	
	return &article, nil
}

// Update updates an existing article
func (s *ArticleStore) Update(id string, req types.CreateArticleRequest) (*types.Article, error) {
	query := `
		UPDATE articles 
		SET title = $2, url = $3, content = $4, summary = $5, analysis = $6, 
		    score = $7, author = $8, published_at = $9, content_vector = $10, 
		    analysis_vector = $11, updated_at = NOW()
		WHERE id = $1
		RETURNING id, external_id, title, url, content, summary, analysis, score, author, 
		          published_at, created_at, updated_at, content_vector, analysis_vector
	`
	
	var article types.Article
	err := s.db.Get(&article, query,
		id,
		req.Title,
		req.URL,
		req.Content,
		req.Summary,
		req.Analysis,
		req.Score,
		req.Author,
		req.PublishedAt,
		vectorToString(req.ContentVector),
		vectorToString(req.AnalysisVector),
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to update article %s: %w", id, err)
	}
	
	return &article, nil
}

// GetSimilarArticles finds articles similar to the given vector
func (s *ArticleStore) GetSimilarArticles(userVector types.Vector, limit, offset int) ([]types.Article, int, error) {
	// First get the total count
	countQuery := `SELECT COUNT(*) FROM articles`
	var total int
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count articles: %w", err)
	}
	
	// Get similar articles using composite ranking (similarity + quality + freshness)
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author,
		       published_at, created_at, updated_at, content_vector, analysis_vector,
		       (content_vector <=> $1::vector) AS content_similarity,
		       (analysis_vector <=> $1::vector) AS analysis_similarity,
		       (
		         -- Similarity components (invert distance: lower distance = higher score)
		         (2.0 - (content_vector <=> $1::vector)) * 0.4 +
		         (2.0 - (analysis_vector <=> $1::vector)) * 0.3 +
		         -- Quality component (normalize by max score in dataset)
		         (score / (SELECT MAX(score) FROM articles)::float) * 0.2 +
		         -- Freshness component (time decay)
		         EXP(-EXTRACT(EPOCH FROM (NOW() - published_at)) / 3600 / 48) * 0.1
		       ) AS personalized_score
		FROM articles
		ORDER BY personalized_score DESC
		LIMIT $2 OFFSET $3
	`
	
	var articles []types.Article
	err := s.db.Select(&articles, query, vectorToString(userVector), limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get similar articles: %w", err)
	}
	
	return articles, total, nil
}

// GetRecentArticles gets the most recently published articles
func (s *ArticleStore) GetRecentArticles(limit, offset int) ([]types.Article, int, error) {
	// First get the total count
	countQuery := `SELECT COUNT(*) FROM articles`
	var total int
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count articles: %w", err)
	}
	
	// Get recent articles
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		ORDER BY published_at DESC, score DESC
		LIMIT $1 OFFSET $2
	`
	
	var articles []types.Article
	err := s.db.Select(&articles, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get recent articles: %w", err)
	}
	
	return articles, total, nil
}

// GetTopDailyArticles gets articles from the last 24 hours ordered by score
func (s *ArticleStore) GetTopDailyArticles(limit, offset int) ([]types.Article, int, error) {
	// 24 hours ago
	dayAgo := time.Now().Add(-24 * time.Hour)
	
	// First get the total count of articles from last 24h
	countQuery := `SELECT COUNT(*) FROM articles WHERE published_at >= $1`
	var total int
	if err := s.db.Get(&total, countQuery, dayAgo); err != nil {
		return nil, 0, fmt.Errorf("failed to count daily articles: %w", err)
	}
	
	// If no articles from last 24h, fall back to recent articles
	if total == 0 {
		return s.GetRecentArticles(limit, offset)
	}
	
	// Get top articles from last 24h
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		WHERE published_at >= $1
		ORDER BY score DESC, published_at DESC
		LIMIT $2 OFFSET $3
	`
	
	var articles []types.Article
	err := s.db.Select(&articles, query, dayAgo, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get top daily articles: %w", err)
	}
	
	return articles, total, nil
}

// GetTopStoriesWithTimeDecay gets articles ranked by HN score with time decay
// Uses formula: score × e^(-age_in_hours / 24)
func (s *ArticleStore) GetTopStoriesWithTimeDecay(limit, offset int) ([]types.Article, int, error) {
	// First get the total count
	countQuery := `SELECT COUNT(*) FROM articles`
	var total int
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count articles: %w", err)
	}

	// Get articles with time decay ranking
	// PostgreSQL: EXTRACT(EPOCH FROM (NOW() - published_at)) / 3600 gets age in hours
	// EXP(-age_in_hours / 24) applies exponential decay with 24-hour half-life
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author,
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles
		ORDER BY (
			score * EXP(
				-EXTRACT(EPOCH FROM (NOW() - published_at)) / 3600 / 48
			)
		) DESC,
		published_at DESC
		LIMIT $1 OFFSET $2
	`

	var articles []types.Article
	err := s.db.Select(&articles, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get top stories with time decay: %w", err)
	}

	return articles, total, nil
}

// DeleteOldArticles removes articles older than the specified duration
func (s *ArticleStore) DeleteOldArticles(olderThan time.Duration) (int, error) {
	cutoff := time.Now().Add(-olderThan)
	
	query := `DELETE FROM articles WHERE published_at < $1`
	result, err := s.db.Exec(query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old articles: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	return int(rowsAffected), nil
}