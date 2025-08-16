import { FeedResponse, FeedParams } from '@/types/api';

const API_BASE_URL = process.env.NODE_ENV === 'development' ? 'http://localhost:8080' : '';

export class ApiClient {
  private token: string | null = null;
  private isDemo: boolean = false;

  setToken(token: string, isDemo: boolean = false) {
    this.token = token;
    this.isDemo = isDemo;
  }

  clearToken() {
    this.token = null;
    this.isDemo = false;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${API_BASE_URL}${endpoint}`;
    
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string>),
    };

    // Add authorization header if not demo mode and not local bypass
    if (this.token && !this.isDemo && this.token !== 'local-bypass') {
      headers.Authorization = `Bearer ${this.token}`;
    }

    try {
      const response = await fetch(url, {
        ...options,
        headers,
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new ApiError(`HTTP ${response.status}: ${errorText}`, response.status);
      }

      return await response.json();
    } catch (error) {
      if (error instanceof ApiError) {
        throw error;
      }
      throw new ApiError(`Network error: ${(error as Error).message}`, 0);
    }
  }

  // Check if API is accessible (for local development bypass)
  async checkApiAccess(): Promise<boolean> {
    try {
      const response = await fetch(`${API_BASE_URL}/feed?limit=1`);
      return response.ok;
    } catch {
      return false;
    }
  }

  // Feed endpoints
  async getFeed(params: FeedParams = {}): Promise<FeedResponse> {
    const searchParams = new URLSearchParams();
    
    if (params.limit) searchParams.set('limit', params.limit.toString());
    if (params.offset) searchParams.set('offset', params.offset.toString());

    const query = searchParams.toString();
    const endpoint = `/feed${query ? `?${query}` : ''}`;

    return this.request<FeedResponse>(endpoint);
  }

  // Health check
  async getHealth(): Promise<{ status: string }> {
    return this.request<{ status: string }>('/health');
  }
}

// Custom error class
export class ApiError extends Error {
  constructor(message: string, public status: number) {
    super(message);
    this.name = 'ApiError';
  }
}

// Singleton instance
export const apiClient = new ApiClient();