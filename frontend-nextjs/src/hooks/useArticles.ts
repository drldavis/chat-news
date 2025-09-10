'use client';

import { useQuery, useInfiniteQuery } from '@tanstack/react-query';
import { apiClient, AuthError } from '@/lib/api';
import { queryKeys } from '@/lib/query';
import { FeedParams, FeedResponse } from '@/types/api';
import { useAuth } from './useAuth';

// Hook for basic feed with pagination
export function useFeed(params: FeedParams = {}) {
  const { clearAuthState } = useAuth();
  
  return useQuery({
    queryKey: queryKeys.feedWithParams(params),
    queryFn: async () => {
      try {
        return await apiClient.getFeed(params);
      } catch (error) {
        // Handle persistent auth failures by clearing auth state
        if (error instanceof AuthError) {
          console.log('Persistent authentication error, clearing auth state');
          clearAuthState();
          // Re-throw the error so the UI can still show the error state
          throw new Error('Your session has expired. Please sign in again.');
        }
        throw error;
      }
    },
    enabled: true, // Will be controlled by auth state in components
  });
}

// Hook for infinite scroll feed
export function useInfiniteFeed(limit: number = 10) {
  const { clearAuthState } = useAuth();
  
  return useInfiniteQuery({
    queryKey: queryKeys.feedWithParams({ limit }),
    queryFn: async ({ pageParam = 0 }) => {
      try {
        return await apiClient.getFeed({ limit, offset: pageParam });
      } catch (error) {
        // Handle persistent auth failures by clearing auth state
        if (error instanceof AuthError) {
          console.log('Persistent authentication error, clearing auth state');
          clearAuthState();
          // Re-throw the error so the UI can still show the error state
          throw new Error('Your session has expired. Please sign in again.');
        }
        throw error;
      }
    },
    getNextPageParam: (lastPage: FeedResponse) => {
      if (lastPage.has_more) {
        return lastPage.offset + lastPage.limit;
      }
      return undefined;
    },
    initialPageParam: 0,
    enabled: true,
  });
}

// Hook for health check
export function useHealth() {
  return useQuery({
    queryKey: queryKeys.health(),
    queryFn: () => apiClient.getHealth(),
    refetchInterval: 30000, // Check every 30 seconds
    retry: false,
  });
}