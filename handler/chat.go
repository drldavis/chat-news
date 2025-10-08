package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// ChatHandler handles WebSocket connections for article discussions
type ChatHandler struct {
	upgrader    websocket.Upgrader
	chatService *service.ChatService
	userService *service.UserService
	authClient  *auth.Client
	corsConfig  *config.CORSConfig
}

// NewChatHandler creates a new chat handler
func NewChatHandler(chatService *service.ChatService, userService *service.UserService, authClient *auth.Client, corsConfig *config.CORSConfig) *ChatHandler {
	h := &ChatHandler{
		chatService: chatService,
		userService: userService,
		authClient:  authClient,
		corsConfig:  corsConfig,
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
	Type      string               `json:"type"`
	UserID    string               `json:"user_id,omitempty"`
	MessageID string               `json:"message_id,omitempty"`
	Message   string               `json:"message,omitempty"`
	Token     string               `json:"token,omitempty"`   // Auth token for authentication
	History   []ChatHistoryMessage `json:"history,omitempty"` // For structured history responses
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

	// Upgrade HTTP connection to WebSocket (no auth required at this stage)
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("Failed to upgrade WebSocket connection",
			"article_id", articleID,
			"error", err)
		return
	}
	defer conn.Close()

	// Handle authentication and subsequent messages
	h.handleAuthentication(conn, articleID)
}

// handleAuthentication waits for auth message and validates user before proceeding
func (h *ChatHandler) handleAuthentication(conn *websocket.Conn, articleID string) {
	// Set timeout for authentication (30 seconds)
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	var authMsg ChatMessage
	err := conn.ReadJSON(&authMsg)
	if err != nil {
		slog.Warn("Failed to read authentication message",
			"article_id", articleID,
			"error", err)
		h.sendError(conn, "AUTH_TIMEOUT", "Failed to receive authentication within timeout")
		return
	}

	// Validate auth message
	if authMsg.Type != "auth" {
		slog.Warn("First message must be auth type",
			"article_id", articleID,
			"received_type", authMsg.Type)
		h.sendError(conn, "AUTH_REQUIRED", "First message must be authentication")
		return
	}

	if authMsg.Token == "" {
		slog.Warn("Auth message missing token",
			"article_id", articleID)
		h.sendError(conn, "INVALID_AUTH", "Authentication token is required")
		return
	}

	// Validate Firebase token
	ctx := context.Background()
	decodedToken, err := h.authClient.VerifyIDToken(ctx, authMsg.Token)
	if err != nil {
		slog.Warn("Invalid Firebase token in WebSocket auth",
			"article_id", articleID,
			"error", err)
		h.sendError(conn, "INVALID_TOKEN", "Invalid or expired authentication token")
		return
	}

	// Extract email from Firebase token
	email, ok := decodedToken.Claims["email"].(string)
	if !ok {
		email = ""
	}

	// Get or create user in database
	user, err := h.userService.GetOrCreateUser(decodedToken.UID, email)
	if err != nil {
		if errors.Is(err, service.ErrSignupDisabled) {
			slog.Warn("User creation blocked by signup configuration in chat",
				"firebase_user_id", decodedToken.UID,
				"email", email,
				"article_id", articleID)
			h.sendError(conn, "SIGNUP_DISABLED", "User signup disabled")
			return
		}

		slog.Error("Failed to get or create user for WebSocket",
			"firebase_user_id", decodedToken.UID,
			"email", email,
			"article_id", articleID,
			"error", err)
		h.sendError(conn, "USER_ERROR", "Failed to authenticate user")
		return
	}

	// Send authentication confirmation
	authResponse := ChatMessage{
		Type:    "auth_success",
		Message: "Authentication successful",
	}
	if err := conn.WriteJSON(authResponse); err != nil {
		slog.Error("Failed to send auth confirmation",
			"user_id", user.ID,
			"article_id", articleID,
			"error", err)
		return
	}

	// Send connection confirmation
	confirmResponse := ChatMessage{
		Type:    "connected",
		Message: fmt.Sprintf("Connected to article %s", articleID[:8]),
	}
	if err := conn.WriteJSON(confirmResponse); err != nil {
		slog.Error("Failed to send connection confirmation",
			"user_id", user.ID,
			"article_id", articleID,
			"error", err)
		return
	}

	// Remove read deadline for regular message handling
	conn.SetReadDeadline(time.Time{})

	// Now handle regular chat messages
	h.handleMessages(conn, user.ID, articleID)
}

// handleMessages processes incoming WebSocket messages
func (h *ChatHandler) handleMessages(conn *websocket.Conn, userID, articleID string) {
	// Track connection start time and activity for debugging disconnections
	connectionStart := time.Now()
	var lastActivityNanos int64
	atomic.StoreInt64(&lastActivityNanos, connectionStart.UnixNano())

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
			// Check if this is any type of WebSocket close error (normal or abnormal)
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) ||
				websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				// Only log abnormal closures (1006 errors)
				if websocket.IsCloseError(err, websocket.CloseAbnormalClosure) {
					connectionDuration := time.Since(connectionStart)
					slog.Warn("WebSocket abnormal closure detected",
						"user_id", userID,
						"article_id", articleID,
						"connection_duration", connectionDuration,
						"error", err)
				}
				break // Connection is closed, exit loop
			} else {
				// Handle other types of errors (JSON parsing, protocol errors, etc.)
				slog.Warn("WebSocket message parsing error",
					"user_id", userID,
					"article_id", articleID,
					"error", err)
				// Send error response but continue listening for more messages
				if sendErr := h.sendError(conn, "PARSE_ERROR", "Invalid message format"); sendErr != nil {
					break
				}
				continue
			}
		}

		// Validate message
		if err := h.validateChatMessage(msg); err != nil {
			slog.Warn("Invalid WebSocket message",
				"user_id", userID,
				"article_id", articleID,
				"error", err)
			if sendErr := h.sendError(conn, "INVALID_MESSAGE", err.Error()); sendErr != nil {
				break
			}
			continue
		}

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
			h.handleHistoryMessage(conn, userID, articleID)
		}
	}
}

// handleJoinMessage processes join requests
func (h *ChatHandler) handleJoinMessage(conn *websocket.Conn, userID, articleID string, msg ChatMessage) {
	// Join logic (validation of user permissions, etc.) will be implemented in Step 2 with service layer
}

// handleQuestionMessage processes user questions
func (h *ChatHandler) handleQuestionMessage(conn *websocket.Conn, userID, articleID string, msg ChatMessage) {
	// Generate message ID server-side
	messageID := uuid.New().String()

	// Process chat message using service layer
	ctx := context.Background()
	response, err := h.chatService.ProcessChatMessage(ctx, userID, articleID, msg.Message)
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
		Type:      "response",
		MessageID: messageID,
		Message:   response.Content,
		// Note: Conversation context is now handled by OpenAI conversation containers
	}
	if err := conn.WriteJSON(chatResponse); err != nil {
		slog.Error("Failed to send chat response", "error", err)
		return
	}
}

// handleHistoryMessage processes chat history requests
func (h *ChatHandler) handleHistoryMessage(conn *websocket.Conn, userID, articleID string) {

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

// sendError sends error response to client, returns error if connection is dead
func (h *ChatHandler) sendError(conn *websocket.Conn, code, message string) error {
	errorResponse := ChatMessage{
		Type:    "error",
		Message: fmt.Sprintf("%s: %s", code, message),
	}

	if err := conn.WriteJSON(errorResponse); err != nil {
		slog.Debug("Failed to send error response (connection may be closed)", "error", err)
		return err
	}
	return nil
}

// validateChatMessage validates incoming WebSocket messages
func (h *ChatHandler) validateChatMessage(msg ChatMessage) error {
	if msg.Type == "" {
		return fmt.Errorf("message type is required")
	}

	switch msg.Type {
	case "auth":
		if strings.TrimSpace(msg.Token) == "" {
			return fmt.Errorf("auth message must include token")
		}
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
	// WebSocket endpoint handles authentication post-connection
	mux.Handle("/ws/chat/", http.HandlerFunc(h.HandleWebSocket))
}

// checkOrigin validates WebSocket connection origins for security
func (h *ChatHandler) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return h.corsConfig.IsOriginAllowed(origin)
}
