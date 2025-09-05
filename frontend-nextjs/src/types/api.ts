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
  created_at: string;
  last_active: string;
  onboarding_completed: boolean;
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

// Chat types
export interface ChatMessage {
  id: string;
  user_id: string;
  article_id: string;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
}

// WebSocket message types
export interface WebSocketMessage {
  type: 'join' | 'question' | 'get_history';
  user_id?: string;
  message?: string;
  previous_response_id?: string;
  message_id?: string;
}

export interface WebSocketResponse {
  type: 'connected' | 'response' | 'history' | 'error';
  article_title?: string;
  article_url?: string;
  message_id?: string;
  message?: string;
  previous_response_id?: string;
  history?: ChatMessage[];
  error?: string;
  code?: string;
}

export interface ChatConnectionState {
  status: 'connecting' | 'connected' | 'disconnected' | 'error';
  error?: string;
}