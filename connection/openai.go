package connection

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// OpenAIClient handles interactions with OpenAI API for article processing and chat
type OpenAIClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// GenerateResponseResult contains both the content and response ID for chat responses
type GenerateResponseResult struct {
	Content    string
	ResponseID string
}



// OpenAIResponsesRequest represents a request to the Responses API
type OpenAIResponsesRequest struct {
	Model string                 `json:"model"`
	Input string                 `json:"input"`
	Tools []ResponsesTool        `json:"tools,omitempty"`
}

// ResponsesTool represents a tool for the Responses API
type ResponsesTool struct {
	Type string `json:"type"`
}

// OpenAIResponsesResponse represents the response from Responses API
type OpenAIResponsesResponse struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	Output []struct {
		ID      string `json:"id,omitempty"`
		Type    string `json:"type"`
		Status  string `json:"status"`
		Role    string `json:"role,omitempty"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content,omitempty"`
	} `json:"output"`
	OutputText string `json:"output_text"`
}

// NewOpenAIClient creates a new OpenAI API client
func NewOpenAIClient(apiKey string) *OpenAIClient {
	return &OpenAIClient{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// =============================================================================
// EMBEDDINGS FUNCTIONS
// =============================================================================

// GetEmbeddings generates embeddings for the given texts
func (c *OpenAIClient) GetEmbeddings(texts []string) ([][]float64, error) {
	type embeddingRequest struct {
		Input          []string `json:"input"`
		Model          string   `json:"model"`
		EncodingFormat string   `json:"encoding_format,omitempty"`
	}

	type embeddingResponse struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}

	req := embeddingRequest{
		Input:          texts,
		Model:          "text-embedding-3-small",
		EncodingFormat: "float",
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", fmt.Sprintf("%s/embeddings", c.baseURL), bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorBody bytes.Buffer
		errorBody.ReadFrom(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, errorBody.String())
	}

	var embeddingResp embeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&embeddingResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	embeddings := make([][]float64, len(embeddingResp.Data))
	for i, data := range embeddingResp.Data {
		embeddings[i] = data.Embedding
	}

	return embeddings, nil
}

// =============================================================================
// ARTICLE PROCESSING FUNCTIONS
// =============================================================================

// AnalyzeArticle analyzes an article using the Responses API with extracted content
func (c *OpenAIClient) AnalyzeArticle(title, content string) (string, error) {
	prompt := fmt.Sprintf(`You are an expert news analyst. Analyze this news article and provide a structured analysis including:
1. Main topic/category (e.g., Technology, Politics, Science, Business, etc.)
2. Key themes and subjects
3. Sentiment (positive/negative/neutral)
4. Target audience
5. Significance/impact level

Article Title: %s

Article Content: %s

Provide a concise analysis in JSON format.`, title, content)

	req := OpenAIResponsesRequest{
		Model: "gpt-4o-mini",
		Input: prompt,
		// No tools needed - content is provided directly
	}

	return c.makeResponsesRequest(req)
}

// GenerateSummary generates a summary for an article using the Responses API
func (c *OpenAIClient) GenerateSummary(title, content, analysis string) (string, error) {
	prompt := fmt.Sprintf(`You are an expert news summarizer. Create a concise, engaging summary of this news article. The summary should:
1. Be 2-3 sentences maximum
2. Capture the key points and significance
3. Be written in an engaging, accessible style
4. Focus on what matters most to readers

Article Title: %s
Article Content: %s
Analysis: %s

Generate only the summary text, no additional formatting.`, title, content, analysis)

	req := OpenAIResponsesRequest{
		Model: "gpt-4o-mini",
		Input: prompt,
		// No tools needed - content is provided directly
	}

	return c.makeResponsesRequest(req)
}

// =============================================================================
// WEB SEARCH FALLBACK FUNCTIONS
// =============================================================================

// AnalyzeArticleWithSearch analyzes an article using OpenAI's web search tool
func (c *OpenAIClient) AnalyzeArticleWithSearch(title, url string) (string, error) {
	prompt := fmt.Sprintf(`Analyze this news article using web search and provide a structured analysis including:
1. Main topic/category (e.g., Technology, Politics, Science, Business, etc.)
2. Key themes and subjects
3. Sentiment (positive/negative/neutral)
4. Target audience
5. Significance/impact level

Article Title: %s
Article URL: %s

Please search for and read the article at the provided URL, then provide a concise analysis in JSON format.`, title, url)

	req := OpenAIResponsesRequest{
		Model: "gpt-4o-mini",
		Input: prompt,
		Tools: []ResponsesTool{
			{
				Type: "web_search_preview",
			},
		},
	}

	return c.makeResponsesRequest(req)
}

// GenerateSummaryWithSearch generates a summary using OpenAI's web search tool
func (c *OpenAIClient) GenerateSummaryWithSearch(title, url string) (string, error) {
	prompt := fmt.Sprintf(`Create a concise, engaging summary of this news article using web search. The summary should:
1. Be 2-3 sentences maximum
2. Capture the key points and significance
3. Be written in an engaging, accessible style
4. Focus on what matters most to readers

Article Title: %s
Article URL: %s

Please search for and read the article at the provided URL, then generate only the summary text, no additional formatting.`, title, url)

	req := OpenAIResponsesRequest{
		Model: "gpt-4o-mini",
		Input: prompt,
		Tools: []ResponsesTool{
			{
				Type: "web_search_preview",
			},
		},
	}

	return c.makeResponsesRequest(req)
}

// =============================================================================
// CHAT FUNCTIONS
// =============================================================================

// GenerateResponse generates a chat response using OpenAI's web search capabilities
func (c *OpenAIClient) GenerateResponse(prompt string) (*GenerateResponseResult, error) {
	// Use the Responses API with web search for chat functionality
	req := OpenAIResponsesRequest{
		Model: "gpt-4o-mini",
		Input: prompt,
		Tools: []ResponsesTool{
			{
				Type: "web_search_preview",
			},
		},
	}

	content, responseID, err := c.makeResponsesRequestWithID(req)
	if err != nil {
		return nil, err
	}
	
	return &GenerateResponseResult{
		Content:    content,
		ResponseID: responseID,
	}, nil
}

// GenerateResponseWithContent generates a chat response using provided content (no web search needed)
func (c *OpenAIClient) GenerateResponseWithContent(prompt string) (*GenerateResponseResult, error) {
	// Use Responses API without web search tools since content is provided in prompt
	req := OpenAIResponsesRequest{
		Model: "gpt-4o-mini",
		Input: prompt,
		// No tools specified - this means no web search, just use the provided content
	}

	content, responseID, err := c.makeResponsesRequestWithID(req)
	if err != nil {
		return nil, err
	}
	
	return &GenerateResponseResult{
		Content:    content,
		ResponseID: responseID,
	}, nil
}

// =============================================================================
// INTERNAL HELPER FUNCTIONS
// =============================================================================


// makeResponsesRequestWithID makes a responses API request and returns the content and response ID
func (c *OpenAIClient) makeResponsesRequestWithID(req OpenAIResponsesRequest) (string, string, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", fmt.Sprintf("%s/responses", c.baseURL), bytes.NewBuffer(reqBody))
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Read the error response body for debugging
		var errorBody bytes.Buffer
		errorBody.ReadFrom(resp.Body)
		return "", "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, errorBody.String())
	}

	var responsesResp OpenAIResponsesResponse
	if err := json.NewDecoder(resp.Body).Decode(&responsesResp); err != nil {
		return "", "", fmt.Errorf("failed to decode response: %w", err)
	}

	// Extract content from message output items
	var content string
	for _, output := range responsesResp.Output {
		if output.Type == "message" && len(output.Content) > 0 {
			content = output.Content[0].Text
			break
		}
	}

	if content == "" {
		return "", "", fmt.Errorf("no content found in message output")
	}

	return content, responsesResp.ID, nil
}

// makeResponsesRequest makes a responses API request and returns the content
func (c *OpenAIClient) makeResponsesRequest(req OpenAIResponsesRequest) (string, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", fmt.Sprintf("%s/responses", c.baseURL), bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Read the error response body for debugging
		var errorBody bytes.Buffer
		errorBody.ReadFrom(resp.Body)
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, errorBody.String())
	}

	var responsesResp OpenAIResponsesResponse
	if err := json.NewDecoder(resp.Body).Decode(&responsesResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}


	// Extract content from message output items
	var content string
	for _, output := range responsesResp.Output {
		if output.Type == "message" && len(output.Content) > 0 {
			content = output.Content[0].Text
			break
		}
	}

	if content == "" {
		return "", fmt.Errorf("no content found in message output")
	}

	return content, nil
}