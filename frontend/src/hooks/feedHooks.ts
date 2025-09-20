
import { useQuery } from '@tanstack/react-query';
import { apiClient, AuthError } from '@/lib/api';
import { queryKeys } from '@/lib/query';
import { FeedParams } from '@/types/api';
import { useAuth } from './useAuth';

// Hook for basic feed with pagination
export function useFeed(params: FeedParams & { enabled?: boolean } = {}) {
  const { clearAuthState } = useAuth();
  const { enabled = true, ...feedParams } = params;

  return useQuery({
    queryKey: queryKeys.feedWithParams(feedParams),
    queryFn: async () => {
      try {
        return await apiClient.getFeed(feedParams);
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
    staleTime: 30 * 60 * 1000, // 30 minutes (per specification)
    enabled,
    retry: (failureCount, error) => {
      // Don't retry for user state errors (422) like missing preference vector
      const feedError = error as any;
      if (feedError?.status === 422 || feedError?.message?.toLowerCase().includes('preference')) {
        return false;
      }
      // Don't retry for auth errors
      if (error instanceof AuthError) {
        return false;
      }
      // Default retry behavior for network/server errors (max 3 retries)
      return failureCount < 3;
    },
  });
}


// Hook for top stories feed (HN score-based ranking)
export function useTopStoriesFeed(params: FeedParams & { enabled?: boolean } = {}) {
  const { clearAuthState } = useAuth();
  const { enabled = true, ...feedParams } = params;

  return useQuery({
    queryKey: ['top-stories-feed', feedParams],
    queryFn: async () => {
      try {
        return await apiClient.getTopStoriesFeed(feedParams);
      } catch (error) {
        // Handle auth failures gracefully
        if (error instanceof AuthError) {
          console.log('Authentication error in top stories feed, clearing auth state');
          clearAuthState();
          throw new Error('Your session has expired. Please sign in again.');
        }
        throw error;
      }
    },
    staleTime: 30 * 60 * 1000, // 30 minutes (per specification)
    enabled,
  });
}

