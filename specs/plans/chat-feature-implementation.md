# Implementation Plan: "Chat About This" Feature

## ⚠️ Important: Pull Request Workflow

**Each implementation step below must be completed in its own separate pull request and merged before proceeding to the next step.** This ensures:
- Code quality through focused reviews
- Incremental progress tracking
- Easier debugging and rollback if needed
- Clear git history for future reference

Do not proceed to the next step until the previous PR has been reviewed and merged into main.

## Progress Tracker

| Step | Description | Status | PR Link | Merged Date |
|------|-------------|--------|---------|-------------|
| 1 | Create Chat Handler (`handler/chat.go`) | ✅ Complete | [#40](https://github.com/drldavis/chat-news/pull/40) | 2025-09-04 |
| 2 | Extend Chat Service (`service/chat.go`) | ✅ Complete | [#41](https://github.com/drldavis/chat-news/pull/41) | 2025-09-05 |
| 2.1 | Production Readiness Fixes | ✅ Complete | [#41](https://github.com/drldavis/chat-news/pull/41) | 2025-09-05 |
| 3 | Extend Chat Store (`store/chat.go`) | ✅ Complete | [#41](https://github.com/drldavis/chat-news/pull/41) | 2025-09-05 |
| 4 | Update Dependencies & Main Registration | ✅ Complete | [#41](https://github.com/drldavis/chat-news/pull/41) | 2025-09-05 |
| 5 | Create Chat Components | ✅ Complete | [#43](https://github.com/drldavis/chat-news/pull/43) | 2025-09-05 |
| 6 | Add Chat Page | ✅ Complete | [#43](https://github.com/drldavis/chat-news/pull/43) | 2025-09-05 |
| 7 | Integrate with Feed | ✅ Complete | [#43](https://github.com/drldavis/chat-news/pull/43) | 2025-09-05 |
| 8 | Backend Testing | ⏳ Pending | - | - |
| 9 | Frontend Testing | ⏳ Pending | - | - |
| 10 | End-to-End Integration | ⏳ Pending | - | - |

**Status Legend:**
- ⏳ Pending - Not started
- 🚧 In Progress - Currently working on
- 👀 In Review - PR open and under review
- ✅ Complete - PR merged

## Current Implementation Status

**✅ Already Implemented:**
- Basic Go server with 3-layer architecture (handler/service/store)
- Database schema with pgvector support and all required tables (articles, users, chat_messages, topics)
- Firebase authentication integration
- Article ingestion system (POST /ingest)
- Basic feed endpoint (GET /feed)
- OpenAI integration for content processing
- User management and authentication handlers
- Database migrations system
- Frontend Next.js setup with shadcn/ui

**❌ Missing for "Chat About This" Feature:**
- WebSocket handler for real-time chat (`/ws/chat/{article_id}`)
- Chat message storage/retrieval logic in service layer
- WebSocket connection management
- Streaming OpenAI responses
- Chat history functionality
- Frontend chat interface and WebSocket integration
- Rate limiting for chat (3 ChatGPT calls/hour per user)

## Phase 1: Backend WebSocket Infrastructure

### 1. Create Chat Handler (`handler/chat.go`)
- Implement WebSocket endpoint `/ws/chat/{article_id}`
- Add connection management and message protocol handling
- Integrate with authentication middleware

### 2. Extend Chat Service (`service/chat.go`)
- Add chat message storage/retrieval methods
- Implement streaming OpenAI responses with web search capability
- Add rate limiting (3 ChatGPT calls/hour per user)
- Add chat history functionality
- Create prompt template that uses GPT web search to access article content

### 3. Extend Chat Store (`store/chat.go`)
- Implement chat_messages CRUD operations
- Add methods for retrieving chat history by article/user

### 4. Update Dependencies
- Add WebSocket library (gorilla/websocket)
- Update main.go to register chat handler routes

## Phase 2: Frontend Chat Interface

### 5. Create Chat Components
- `ChatInterface.tsx` - Main chat container with WebSocket connection
- `MessageBubble.tsx` - Individual message display
- `ChatInput.tsx` - Message input form
- `useChatWebSocket.tsx` - Custom hook for WebSocket management

### 6. Add Chat Page
- Create `/chat/[articleId]` page
- Integrate with existing authentication context
- Add error handling and connection states

### 7. Integrate with Feed
- Add "Chat about this" buttons to ArticleCard components
- Update navigation to support article-specific chat routes

## Phase 3: Testing & Integration

### 8. Backend Testing
- Test WebSocket connections and message flow
- Verify rate limiting functionality
- Test chat history retrieval

### 9. Frontend Testing
- Test WebSocket reconnection logic
- Verify streaming message display
- Test error handling and loading states

### 10. End-to-End Integration
- Test complete flow from feed → chat → message history
- Verify authentication integration
- Test concurrent user sessions

## Technical Decisions

**WebSocket Library**: Use `gorilla/websocket` (Go standard)
**Rate Limiting**: In-memory sliding window (as per specs)
**Message Storage**: Use existing `chat_messages` table schema
**Frontend State**: Use custom WebSocket hook with React Context
**Error Handling**: Circuit breaker pattern for OpenAI API failures
**Content Access Strategy**: Use GPT's built-in web search instead of storing full article content
**Connection Management**: 30-minute inactivity timer to close idle WebSocket connections and prevent resource leaks
**Response Protocol**: Single response message for simplicity (streaming can be added later if needed)

## Production Readiness Fixes (Step 2.1)

**Critical Issues Identified:**
1. **Race Condition**: WebSocket activity tracking uses shared pointer without synchronization
2. **Resource Leak**: Rate limiter cleanup goroutine has no shutdown mechanism
3. **Security**: CORS CheckOrigin allows all origins (development setting)

**Fixes:**
1. **Fix Race Condition**: Replace pointer sharing with atomic operations for thread-safe activity tracking
2. **Fix Rate Limiter Lifecycle**: Add proper shutdown mechanism to prevent goroutine accumulation
3. **Fix CORS Security**: Implement proper origin checking for production deployment

## GPT Web Search Prompt Strategy

Instead of storing and parsing full article content, we'll leverage GPT's web search capability:

### System Prompt Template:
```
You are an AI assistant helping users discuss and understand a specific news article. Your role is to:

1. First, access and read the article at the provided URL using web search
2. Answer questions about the article content accurately and thoughtfully  
3. Provide additional context or explanations when helpful
4. Draw connections to related topics or implications
5. Maintain focus on the article being discussed
6. Be conversational and engaging while remaining informative

Article to discuss:
- Title: {{article.title}}
- URL: {{article.url}}
- Summary: {{article.summary}}

Previous conversation history:
{{chat_history}}

User Question: {{user_question}}

Please read the article at the provided URL and then provide a helpful response.
```

### Benefits:
- **No Complex Parsing**: Eliminates need for website content extraction
- **Always Fresh**: GPT accesses current article version
- **Reduced Storage**: Only store metadata (title, URL, summary)
- **Better Accuracy**: GPT reads formatted article as users see it
- **Dynamic Content**: Handles articles that update over time

## Message Protocol (from v1 specs)

### Client → Server:
```json
// Start new chat session
{
  "type": "join",
  "user_id": "123"
}

// Send question
{
  "type": "question", 
  "content": "What are the main implications of this?",
  "message_id": "msg_001"
}

// Request chat history
{
  "type": "get_history"
}
```

### Server → Client:
```json
// Connection confirmation
{
  "type": "connected",
  "article_title": "HN Article Title",
  "article_url": "https://..."
}

// Complete response (streaming can be added later if needed)
{
  "type": "response",
  "message_id": "msg_001",
  "message": "Based on the article, the main implications are...",
  "previous_response_id": "openai_response_123"
}

// Error handling
{
  "type": "error",
  "message": "Article not found",
  "code": "ARTICLE_NOT_FOUND"
}
```

This implementation will complete the missing "chat about this" functionality according to the v1 specs, enabling users to have real-time conversations about news articles with AI assistance.