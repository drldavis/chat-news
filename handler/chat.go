package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/drldavis/chat-news/middleware"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// ChatHandler handles WebSocket connections for article discussions
type ChatHandler struct {
	upgrader websocket.Upgrader
}

// NewChatHandler creates a new chat handler
func NewChatHandler() *ChatHandler {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			// TODO: Implement proper origin checking for production
			return true
		},
	}

	return &ChatHandler{
		upgrader: upgrader,
	}
}

// ChatMessage represents all WebSocket messages (bidirectional)
type ChatMessage struct {
	Type               string `json:"type"`
	UserID             string `json:"user_id,omitempty"`
	MessageID          string `json:"message_id,omitempty"`
	PreviousResponseID string `json:"previous_response_id,omitempty"` // OpenAI response ID for conversation context
	Message            string `json:"message,omitempty"`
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
		http.Error(w, "Invalid article ID format", http.StatusBadRequest)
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
	// OpenAI streaming integration will be implemented in Step 2 with service layer
	// TODO Step 2: Generate message_id server-side (using uuid.New()) instead of requiring client to provide it
	// TODO Step 2: Use previous_response_id to chain OpenAI responses for conversation context
	// TODO Step 2: Store OpenAI response.id and return it to client for future context
	// This mock response demonstrates the streaming protocol

	// Send response start
	startResponse := ChatMessage{
		Type:      "response_start",
		MessageID: msg.MessageID,
	}
	if err := conn.WriteJSON(startResponse); err != nil {
		slog.Error("Failed to send response start", "error", err)
		return
	}

	// Send mock response chunk - demonstrates streaming protocol
	chunkResponse := ChatMessage{
		Type:      "response_chunk",
		MessageID: msg.MessageID,
		Message:   fmt.Sprintf("Mock response to: %s (OpenAI integration in Step 2)", msg.Message),
	}
	if err := conn.WriteJSON(chunkResponse); err != nil {
		slog.Error("Failed to send response chunk", "error", err)
		return
	}

	// Send response end
	endResponse := ChatMessage{
		Type:      "response_end",
		MessageID: msg.MessageID,
	}
	if err := conn.WriteJSON(endResponse); err != nil {
		slog.Error("Failed to send response end", "error", err)
		return
	}
}

// handleHistoryMessage processes chat history requests
func (h *ChatHandler) handleHistoryMessage(conn *websocket.Conn, userID, articleID string, msg ChatMessage) {
	// Chat history retrieval will be implemented in Step 2 with service layer
	slog.Info("Chat history requested",
		"user_id", userID,
		"article_id", articleID)

	// For now, send empty history response
	historyResponse := ChatMessage{
		Type:    "history",
		Message: "Chat history will be available after service integration (Step 2)",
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
		// TODO Step 2: Remove this validation when we generate message_id server-side
		if msg.MessageID == "" {
			return fmt.Errorf("message ID is required for questions")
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
