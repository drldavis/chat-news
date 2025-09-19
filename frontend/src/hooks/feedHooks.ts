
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

