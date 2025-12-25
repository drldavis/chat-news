// API types based on the Go backend
export interface Article {
  id: string;
  external_id: string;
  title: string;
  url: string;
  content: string;
  summary: string;
  analysis: string;
  score: number;
  author: string;
  published_at: string;
  created_at: string;
  updated_at: string;
}

export interface FeedResponse {
  articles: Article[];
  total: number;
  offset: number;
  limit: number;
  has_more: boolean;
}

export interface User {
  id: string;
  firebase_user_id: string;
  email: string;
  daily_token_usage: number;
  preferences_vector: number[];
  plan_tier: string;
  plan_status: string;
  stripe_customer_id?: string | null;
  stripe_subscription_id?: string | null;
  plan_renews_at?: string | null;
  current_period_start?: string | null;
  current_period_end?: string | null;
  created_at: string;
  last_active: string;
  onboarding_completed: boolean;
}

export interface Topic {
  id: string;
  name: string;
  description: string;
  embedding: number[];
}

export interface IngestResponse {
  processed_articles: number;
  new_articles: number;
  updated_articles: number;
  skipped_articles: number;
  errors?: string[];
}

export interface ApiError {
  message: string;
  status: number;
}

// Query parameters
export interface FeedParams extends Record<string, unknown> {
  limit?: number;
  offset?: number;
}

export interface AuthToken {
  token: string;
  isDemo: boolean;
}

// Chat message for UI display (separate from WebSocket protocol)
export interface ChatMessage {
  id: string;
  user_id: string;
  article_id: string;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
}

// Chat history message as returned by backend in WebSocket responses
export interface ChatHistoryMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
}

// WebSocket protocol message - matches backend ChatMessage struct exactly
export interface WebSocketMessage {
  type: 'auth' | 'join' | 'question' | 'get_history' | 'auth_success' | 'connected' | 'response' | 'history' | 'error';
  user_id?: string;
  message_id?: string;
  message?: string;
  token?: string;
  history?: ChatHistoryMessage[];
}

// Type alias for clarity - backend uses same struct for both directions
export type WebSocketResponse = WebSocketMessage;

export type ChatConnectionState = 'connecting' | 'connected' | 'disconnected' | 'error';
