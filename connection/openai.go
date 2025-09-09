package connection

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// OpenAIClient handles interactions with OpenAI API
type OpenAIClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// OpenAIEmbeddingRequest represents a request for embeddings
type OpenAIEmbeddingRequest struct {
	Input          []string `json:"input"`
	Model          string   `json:"model"`
	EncodingFormat string   `json:"encoding_format,omitempty"`
}

// OpenAIEmbeddingResponse represents the response from embeddings API
type OpenAIEmbeddingResponse struct {
	Object string `json:"object"`
	Data   []struct {
		Object    string    `json:"object"`
		Index     int       `json:"index"`
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

// OpenAIChatRequest represents a chat completion request
type OpenAIChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
	Tools       []Tool        `json:"tools,omitempty"`
}

// Tool represents a tool that can be used in chat completions
type Tool struct {
	Type string   `json:"type"`
	Name string   `json:"name,omitempty"`
}

// ChatMessage represents a single message in a chat
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OpenAIChatResponse represents the response from chat completion API
type OpenAIChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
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

// GetEmbeddings generates embeddings for the given texts
func (c *OpenAIClient) GetEmbeddings(texts []string) ([][]float64, error) {
	req := OpenAIEmbeddingRequest{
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
		// Read the error response body for debugging
		var errorBody bytes.Buffer
		errorBody.ReadFrom(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, errorBody.String())
	}

	var embeddingResp OpenAIEmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&embeddingResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	embeddings := make([][]float64, len(embeddingResp.Data))
	for i, data := range embeddingResp.Data {
		embeddings[i] = data.Embedding
	}

	return embeddings, nil
}

// AnalyzeArticle analyzes an article using ChatGPT
func (c *OpenAIClient) AnalyzeArticle(title, content string) (string, error) {
	prompt := fmt.Sprintf(`Analyze this news article and provide a structured analysis including:
1. Main topic/category (e.g., Technology, Politics, Science, Business, etc.)
2. Key themes and subjects
3. Sentiment (positive/negative/neutral)
4. Target audience
5. Significance/impact level

Article Title: %s

Article Content: %s

Provide a concise analysis in JSON format.`, title, content)

	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "You are a expert news analyst. Analyze articles and provide structured insights in JSON format.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	req := OpenAIChatRequest{
		Model:       "gpt-4o-mini",
		Messages:    messages,
		MaxTokens:   500,
		Temperature: 0.3,
	}

	return c.makeChatRequest(req)
}

// GenerateSummary generates a summary for an article
func (c *OpenAIClient) GenerateSummary(title, content, analysis string) (string, error) {
	prompt := fmt.Sprintf(`Create a concise, engaging summary of this news article. The summary should:
1. Be 2-3 sentences maximum
2. Capture the key points and significance
3. Be written in an engaging, accessible style
4. Focus on what matters most to readers

Article Title: %s
Article Content: %s
Analysis: %s

Generate only the summary text, no additional formatting.`, title, content, analysis)

	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "You are an expert news summarizer. Create concise, engaging summaries that capture the essence of articles.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	req := OpenAIChatRequest{
		Model:       "gpt-4o-mini",
		Messages:    messages,
		MaxTokens:   150,
		Temperature: 0.5,
	}

	return c.makeChatRequest(req)
}

// GenerateResponseResult contains both the content and response ID
type GenerateResponseResult struct {
	Content    string
	ResponseID string
}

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

// ExtractWebContent extracts content from a web URL using OpenAI's web search tool
func (c *OpenAIClient) ExtractWebContent(url string) (string, error) {
	prompt := fmt.Sprintf(`Please extract the main content from this URL: %s

Provide a comprehensive summary that includes:
1. The main content and key points
2. Important details and context
3. Any relevant data or findings mentioned

Return only the extracted content, no additional formatting or metadata.`, url)

	// Use the Responses API with web search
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

// makeChatRequest makes a chat completion request and returns the content
func (c *OpenAIClient) makeChatRequest(req OpenAIChatRequest) (string, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", fmt.Sprintf("%s/chat/completions", c.baseURL), bytes.NewBuffer(reqBody))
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

	var chatResp OpenAIChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response choices returned")
	}

	return chatResp.Choices[0].Message.Content, nil
}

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