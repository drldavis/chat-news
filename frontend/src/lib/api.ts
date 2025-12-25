import { FeedResponse, FeedParams, Article, Topic, User } from '@/types/api';
import { auth } from './firebase';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

/**
 * API Client with automatic token refresh and retry logic
 * 
 * Handles three scenarios for expired tokens:
 * 1. No token provided → continues without auth (anonymous user)
 * 2. Valid token → continues with user context  
 * 3. Invalid/expired token → attempts refresh, retries request, or throws AuthError
 */
export class ApiClient {
  private token: string | null = null;
  // Prevents multiple simultaneous token refresh attempts
  private refreshingToken: Promise<string | null> | null = null;

  // =============================================================================
  // TOKEN MANAGEMENT
  // =============================================================================

  setToken(token: string) {
    this.token = token;
  }

  clearToken() {
    this.token = null;
  }

  /**
   * Get a fresh token from Firebase with deduplication
   * If multiple requests need token refresh simultaneously, they'll share the same promise
   */
  private async getRefreshToken(): Promise<string | null> {
    if (this.refreshingToken) {
      return this.refreshingToken;
    }

    this.refreshingToken = this.doRefreshToken();
    const result = await this.refreshingToken;
    this.refreshingToken = null;
    return result;
  }

  /**
   * Actually perform the token refresh via Firebase
   */
  private async doRefreshToken(): Promise<string | null> {
    try {
      if (!auth?.currentUser) {
        console.warn('No current user available for token refresh');
        return null;
      }

      // Force refresh the token (true = force refresh)
      const freshToken = await auth.currentUser.getIdToken(true);
      this.setToken(freshToken);
      return freshToken;
    } catch (error) {
      console.error('Token refresh failed:', error);
      return null;
    }
  }

  // =============================================================================
  // HTTP REQUEST HANDLING WITH RETRY LOGIC  
  // =============================================================================

  /**
   * Core request method with automatic token refresh and retry logic
   * 
   * @param endpoint - API endpoint (e.g., '/api/feed')
   * @param options - Fetch options (method, body, etc.)
   * @param retryCount - Current retry attempt (internal use)
   * 
   * Flow:
   * 1. Make request with current token
   * 2. If 401 and retries remaining: refresh token + retry
   * 3. If token refresh fails: throw AuthError (triggers logout)
   * 4. Otherwise: throw ApiError for other HTTP errors
   */
  private async request<T>(
    endpoint: string,
    options: RequestInit = {},
    retryCount: number = 0
  ): Promise<T> {
    const maxRetries = 2;
    const url = `${API_BASE_URL}${endpoint}`;
    
    // Setup request headers
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string>),
    };

    // Add authorization header if token exists
    if (this.token) {
      headers.Authorization = `Bearer ${this.token}`;
    }

    try {
      const response = await fetch(url, {
        ...options,
        headers,
      });

      // Handle 401 Unauthorized with token refresh and retry
      if (response.status === 401 && retryCount < maxRetries) {
        console.log(`401 error, attempting token refresh (attempt ${retryCount + 1}/${maxRetries})`);
        
        const freshToken = await this.getRefreshToken();
        if (freshToken) {
          console.log('Token refreshed successfully, retrying request');
          // Recursive retry with fresh token
          return this.request<T>(endpoint, options, retryCount + 1);
        } else {
          // Token refresh failed - this means the user needs to re-authenticate
          throw new AuthError('Failed to refresh authentication token', 401);
        }
      }

      // Handle other HTTP errors
      if (!response.ok) {
        const errorText = await response.text();
        throw new ApiError(`HTTP ${response.status}: ${errorText}`, response.status);
      }

      return await response.json();
    } catch (error) {
      // Re-throw our custom errors as-is
      if (error instanceof ApiError || error instanceof AuthError) {
        throw error;
      }
      // Wrap network/fetch errors
      throw new ApiError(`Network error: ${(error as Error).message}`, 0);
    }
  }


  // =============================================================================
  // PUBLIC API ENDPOINTS
  // =============================================================================

  /**
   * Get feed articles with optional pagination
   * Supports both authenticated (personalized) and anonymous (top stories) users
   */
  async getFeed(params: FeedParams = {}): Promise<FeedResponse> {
    const searchParams = new URLSearchParams();

    if (params.limit) searchParams.set('limit', params.limit.toString());
    if (params.offset) searchParams.set('offset', params.offset.toString());

    const query = searchParams.toString();
    const endpoint = `/api/feed${query ? `?${query}` : ''}`;

    return this.request<FeedResponse>(endpoint);
  }

  /**
   * Get top stories feed (HN score-based ranking, no personalization)
   * Available to all users regardless of preference vector status
   */
  async getTopStoriesFeed(params: FeedParams = {}): Promise<FeedResponse> {
    const searchParams = new URLSearchParams();

    if (params.limit) searchParams.set('limit', params.limit.toString());
    if (params.offset) searchParams.set('offset', params.offset.toString());

    const query = searchParams.toString();
    const endpoint = `/api/feed/top-stories${query ? `?${query}` : ''}`;

    return this.request<FeedResponse>(endpoint);
  }

  /**
   * Get a single article by ID
   * Supports both authenticated and anonymous users
   */
  async getArticle(id: string): Promise<Article> {
    return this.request<Article>(`/api/articles/${id}`);
  }

  /**
   * Get available onboarding topics
   * Public endpoint - no authentication required
   */
  async getOnboardingTopics(): Promise<{ topics: Topic[] }> {
    return this.request<{ topics: Topic[] }>('/api/onboarding/topics');
  }

  /**
   * Complete onboarding with selected topics
   * Requires authentication
   */
  async completeOnboarding(selectedTopics: string[]): Promise<{ status: string }> {
    return this.request<{ status: string }>('/api/onboarding/complete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ selected_topics: selectedTopics }),
    });
  }

  /**
   * Get the current authenticated user's profile, including subscription details
   */
  async getCurrentUser(): Promise<{ user: User }> {
    return this.request<{ user: User }>('/api/users/me');
  }

  /**
   * Create a Stripe Checkout session for upgrading to the paid plan
   */
  async createCheckoutSession(plan: string): Promise<{ url: string }> {
    return this.request<{ url: string }>('/api/billing/checkout', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ plan }),
    });
  }

  /**
   * Create a Stripe billing portal session for managing an existing subscription
   */
  async createBillingPortalSession(): Promise<{ url: string }> {
    return this.request<{ url: string }>('/api/billing/portal', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
    });
  }

}

// =============================================================================
// ERROR CLASSES
// =============================================================================

/**
 * Standard API error for HTTP failures (4xx, 5xx responses)
 */
export class ApiError extends Error {
  constructor(message: string, public status: number) {
    super(message);
    this.name = 'ApiError';
  }
}

/**
 * Authentication error - indicates persistent token issues that require re-login
 * Thrown when token refresh fails after multiple attempts
 */
export class AuthError extends Error {
  constructor(message: string, public status: number) {
    super(message);
    this.name = 'AuthError';
  }
}

// =============================================================================
// SINGLETON INSTANCE
// =============================================================================

export const apiClient = new ApiClient();
