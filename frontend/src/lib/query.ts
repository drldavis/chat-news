import { QueryClient } from '@tanstack/react-query';

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000, // 5 minutes
      gcTime: 10 * 60 * 1000, // 10 minutes (formerly cacheTime)
      retry: (failureCount, error) => {
        // Don't retry for auth errors
        const apiError = error as { status?: number };
        if (apiError?.status === 401 || apiError?.status === 403) {
          return false;
        }
        return failureCount < 3;
      },
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: false,
    },
  },
});

// Query keys factory
export const queryKeys = {
  all: ['api'] as const,
  feed: () => [...queryKeys.all, 'feed'] as const,
  feedWithParams: (params: Record<string, unknown>) =>
    [...queryKeys.feed(), params] as const,
  currentUser: () => [...queryKeys.all, 'current-user'] as const,
} as const;
