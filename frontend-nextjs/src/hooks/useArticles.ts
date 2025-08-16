'use client';

import { useQuery, useInfiniteQuery } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import { queryKeys } from '@/lib/query';
import { FeedParams, FeedResponse } from '@/types/api';

// Hook for basic feed with pagination
export function useFeed(params: FeedParams = {}) {
  return useQuery({
    queryKey: queryKeys.feedWithParams(params),
    queryFn: () => apiClient.getFeed(params),
    enabled: true, // Will be controlled by auth state in components
  });
}

// Hook for infinite scroll feed
export function useInfiniteFeed(limit: number = 10) {
  return useInfiniteQuery({
    queryKey: queryKeys.feedWithParams({ limit }),
    queryFn: ({ pageParam = 0 }) => 
      apiClient.getFeed({ limit, offset: pageParam }),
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