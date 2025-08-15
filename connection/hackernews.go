package connection

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"
)

// HackerNewsClient handles interactions with the HackerNews API
type HackerNewsClient struct {
	baseURL    string
	httpClient *http.Client
}

// HNStory represents a HackerNews story
type HNStory struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Score       int    `json:"score"`
	Time        int64  `json:"time"`
	By          string `json:"by"`
	Descendants int    `json:"descendants"`
	Type        string `json:"type"`
}

// NewHackerNewsClient creates a new HackerNews API client
func NewHackerNewsClient() *HackerNewsClient {
	return &HackerNewsClient{
		baseURL: "https://hacker-news.firebaseio.com/v0",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetTopStoryIDs fetches the list of top story IDs from HackerNews
func (c *HackerNewsClient) GetTopStoryIDs() ([]int, error) {
	url := fmt.Sprintf("%s/topstories.json", c.baseURL)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch top stories: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var storyIDs []int
	if err := json.NewDecoder(resp.Body).Decode(&storyIDs); err != nil {
		return nil, fmt.Errorf("failed to decode story IDs: %w", err)
	}

	return storyIDs, nil
}

// GetStory fetches a single story by ID
func (c *HackerNewsClient) GetStory(id int) (*HNStory, error) {
	url := fmt.Sprintf("%s/item/%d.json", c.baseURL, id)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch story %d: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d for story %d", resp.StatusCode, id)
	}

	var story HNStory
	if err := json.NewDecoder(resp.Body).Decode(&story); err != nil {
		return nil, fmt.Errorf("failed to decode story %d: %w", id, err)
	}

	return &story, nil
}

// GetTopStories fetches the top N stories with full details
func (c *HackerNewsClient) GetTopStories(limit int) ([]*HNStory, error) {
	if limit <= 0 {
		limit = 200
	}

	// Get story IDs
	storyIDs, err := c.GetTopStoryIDs()
	if err != nil {
		return nil, err
	}

	// Limit to requested number
	if len(storyIDs) > limit {
		storyIDs = storyIDs[:limit]
	}

	// Fetch stories concurrently with rate limiting
	stories := make([]*HNStory, 0, len(storyIDs))
	semaphore := make(chan struct{}, 10) // Limit concurrent requests
	results := make(chan *HNStory, len(storyIDs))
	errors := make(chan error, len(storyIDs))

	for _, id := range storyIDs {
		go func(storyID int) {
			semaphore <- struct{}{} // Acquire
			defer func() { <-semaphore }() // Release

			story, err := c.GetStory(storyID)
			if err != nil {
				errors <- err
				return
			}

			// Only include stories with URLs (not Ask HN, Show HN text posts)
			if story.URL != "" && story.Type == "story" {
				results <- story
			} else {
				results <- nil
			}
		}(id)
	}

	// Collect results
	for i := 0; i < len(storyIDs); i++ {
		select {
		case story := <-results:
			if story != nil {
				stories = append(stories, story)
			}
		case err := <-errors:
			// Log error but continue processing other stories
			fmt.Printf("Error fetching story: %v\n", err)
		case <-time.After(60 * time.Second):
			return nil, fmt.Errorf("timeout fetching stories")
		}
	}

	// Sort by score (highest first)
	sort.Slice(stories, func(i, j int) bool {
		return stories[i].Score > stories[j].Score
	})

	return stories, nil
}