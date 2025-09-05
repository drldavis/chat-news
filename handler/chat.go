package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// ChatHandler handles WebSocket connections for article discussions
type ChatHandler struct {
	upgrader    websocket.Upgrader
	chatService *service.ChatService
}

// NewChatHandler creates a new chat handler
func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	h := &ChatHandler{
		chatService: chatService,
	}

	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     h.checkOrigin,
	}

	return h
}

// ChatMessage represents all WebSocket messages (bidirectional)
type ChatMessage struct {
	Type               string               `json:"type"`
	UserID             string               `json:"user_id,omitempty"`
	MessageID          string               `json:"message_id,omitempty"`
	PreviousResponseID string               `json:"previous_response_id,omitempty"` // OpenAI response ID for conversation context
	Message            string               `json:"message,omitempty"`
	History            []ChatHistoryMessage `json:"history,omitempty"` // For structured history responses
}

// ChatHistoryMessage represents a single message in chat history
type ChatHistoryMessage struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"` // 'user' or 'assistant'
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// HandleWebSocket upgrades HTTP connection to WebSocket for chat
func (h *ChatHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Extract article ID from URL path
	// Expected format: /ws/chat/{article_id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 3 || pathParts[0] != "ws" || pathParts[1] != "chat" {
		http.Error(w, "Invalid WebSocket path", http.StatusBadRequest)
		return
	}
	articleID := pathParts[2]

	// Validate article ID format (UUID)
	_, err := uuid.Parse(articleID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid article ID format: %s must be a valid UUID", articleID), http.StatusBadRequest)
		return
	}

	// Get user ID from auth context
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("Failed to upgrade WebSocket connection",
			"user_id", userID,
			"article_id", articleID,
			"error", err)
		return
	}
	defer conn.Close()

	slog.Info("WebSocket connection established",
		"user_id", userID,
		"article_id", articleID)

	// Send connection confirmation
	// Note: Article details will be retrieved from service layer in Step 2
	confirmResponse := ChatMessage{
		Type:    "connected",
		Message: fmt.Sprintf("Connected to article %s", articleID[:8]), // Placeholder until service integration
	}

	if err := conn.WriteJSON(confirmResponse); err != nil {
		slog.Error("Failed to send connection confirmation",
			"user_id", userID,
			"article_id", articleID,
			"error", err)
		return
	}

	// Handle WebSocket messages
	h.handleMessages(conn, userID, articleID)
}

// handleMessages processes incoming WebSocket messages
func (h *ChatHandler) handleMessages(conn *websocket.Conn, userID, articleID string) {
	// Track last activity for idle connection cleanup using atomic operations
	var lastActivityNanos int64
	atomic.StoreInt64(&lastActivityNanos, time.Now().UnixNano())

	// Start inactivity cleanup goroutine
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				lastActivity := time.Unix(0, atomic.LoadInt64(&lastActivityNanos))
				idleDuration := time.Since(lastActivity)
				if idleDuration > 30*time.Minute {
					slog.Info("Closing idle WebSocket connection",
						"user_id", userID,
						"article_id", articleID,
						"idle_duration", idleDuration)
					conn.Close()
					return
				}
			case <-done:
				return
			}
		}
	}()
	defer close(done)

	for {
		var msg ChatMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("WebSocket read error",
					"user_id", userID,
					"article_id", articleID,
					"error", err)
				break // Connection is broken, exit loop
			} else {
				// Handle other types of errors (JSON parsing, protocol errors, etc.)
				slog.Warn("WebSocket message parsing error",
					"user_id", userID,
					"article_id", articleID,
					"error", err)
				// Send error response but continue listening for more messages
				h.sendError(conn, "PARSE_ERROR", "Invalid message format")
				continue
			}
		}

		// Validate message
		if err := h.validateChatMessage(msg); err != nil {
			slog.Warn("Invalid WebSocket message",
				"user_id", userID,
				"article_id", articleID,
				"error", err)
			h.sendError(conn, "INVALID_MESSAGE", err.Error())
			continue
		}

		slog.Info("Received WebSocket message",
			"user_id", userID,
			"article_id", articleID,
			"message_type", msg.Type)

		// Update activity timestamp for interactive messages using atomic operations
		if msg.Type == "question" || msg.Type == "get_history" {
			atomic.StoreInt64(&lastActivityNanos, time.Now().UnixNano())
		}

		// Handle different message types
		switch msg.Type {
		case "join":
			h.handleJoinMessage(conn, userID, articleID, msg)
		case "question":
			h.handleQuestionMessage(conn, userID, articleID, msg)
		case "get_history":
			h.handleHistoryMessage(conn, userID, articleID, msg)
		}
	}
}

// handleJoinMessage processes join requests
func (h *ChatHandler) handleJoinMessage(conn *websocket.Conn, userID, articleID string, msg ChatMessage) {
	// Join logic (validation of user permissions, etc.) will be implemented in Step 2 with service layer
	slog.Info("User joined chat",
		"user_id", userID,
		"article_id", articleID)
}

// handleQuestionMessage processes user questions
func (h *ChatHandler) handleQuestionMessage(conn *websocket.Conn, userID, articleID string, msg ChatMessage) {
	// Generate message ID server-side
	messageID := uuid.New().String()

	// Process chat message using service layer
	ctx := context.Background()
	response, err := h.chatService.ProcessChatMessage(ctx, userID, articleID, msg.Message, msg.PreviousResponseID)
	if err != nil {
		slog.Error("Failed to process chat message",
			"user_id", userID,
			"article_id", articleID,
			"error", err)

		// Send error response
		errorResponse := ChatMessage{
			Type:      "error",
			MessageID: messageID,
			Message:   fmt.Sprintf("Failed to process message: %v", err),
		}
		conn.WriteJSON(errorResponse)
		return
	}

	// Send complete response
	chatResponse := ChatMessage{
		Type:               "response",
		MessageID:          messageID,
		Message:            response.Content,
		PreviousResponseID: response.ResponseID, // Send back the OpenAI response ID for future requests
	}
	if err := conn.WriteJSON(chatResponse); err != nil {
		slog.Error("Failed to send chat response", "error", err)
		return
	}
}

// handleHistoryMessage processes chat history requests
func (h *ChatHandler) handleHistoryMessage(conn *websocket.Conn, userID, articleID string, msg ChatMessage) {
	slog.Info("Chat history requested",
		"user_id", userID,
		"article_id", articleID)

	// Retrieve chat history using service layer
	history, err := h.chatService.GetChatHistory(userID, articleID)
	if err != nil {
		slog.Error("Failed to get chat history",
			"user_id", userID,
			"article_id", articleID,
			"error", err)

		// Send error response
		errorResponse := ChatMessage{
			Type:    "error",
			Message: fmt.Sprintf("Failed to retrieve chat history: %v", err),
		}
		conn.WriteJSON(errorResponse)
		return
	}

	// Convert database messages to structured history format
	historyMessages := make([]ChatHistoryMessage, len(history))
	for i, msg := range history {
		historyMessages[i] = ChatHistoryMessage{
			ID:        msg.ID,
			Role:      msg.Role,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt,
		}
	}

	historyResponse := ChatMessage{
		Type:    "history",
		History: historyMessages,
	}

	if err := conn.WriteJSON(historyResponse); err != nil {
		slog.Error("Failed to send history response", "error", err)
	}
}

// sendError sends error response to client
func (h *ChatHandler) sendError(conn *websocket.Conn, code, message string) {
	errorResponse := ChatMessage{
		Type:    "error",
		Message: fmt.Sprintf("%s: %s", code, message),
	}

	if err := conn.WriteJSON(errorResponse); err != nil {
		slog.Error("Failed to send error response", "error", err)
	}
}

// validateChatMessage validates incoming WebSocket messages
func (h *ChatHandler) validateChatMessage(msg ChatMessage) error {
	if msg.Type == "" {
		return fmt.Errorf("message type is required")
	}

	switch msg.Type {
	case "join":
		// Join message doesn't need additional validation
	case "question":
		if strings.TrimSpace(msg.Message) == "" {
			return fmt.Errorf("question message cannot be empty")
		}
	case "get_history":
		// History request doesn't need additional validation
	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}

	return nil
}

// SetupRoutes registers the chat handler routes
func (h *ChatHandler) SetupRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// WebSocket endpoint requires authentication
	mux.Handle("/ws/chat/", authMiddleware.RequireAuth(http.HandlerFunc(h.HandleWebSocket)))
}

// checkOrigin validates WebSocket connection origins for security
func (h *ChatHandler) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	
	// Allow requests with no origin (same-origin requests)
	if origin == "" {
		return true
	}

	// TODO: Replace with environment-specific allowed origins
	allowedOrigins := []string{
		"http://localhost:3000",    // Next.js dev server
		"http://localhost:8080",    // Local testing
		"https://your-domain.com",  // Production domain - replace with actual domain
	}

	for _, allowedOrigin := range allowedOrigins {
		if origin == allowedOrigin {
			return true
		}
	}

	slog.Warn("WebSocket connection blocked: invalid origin",
		"origin", origin,
		"allowed_origins", allowedOrigins)

	return false
}
