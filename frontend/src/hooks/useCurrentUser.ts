import { useQuery } from '@tanstack/react-query';
import { apiClient, AuthError } from '@/lib/api';
import { queryKeys } from '@/lib/query';
import { useAuth } from './useAuth';
import { User } from '@/types/api';

export function useCurrentUser(enabled: boolean = true) {
  const { clearAuthState } = useAuth();

  return useQuery<User>({
    queryKey: queryKeys.currentUser(),
    queryFn: async () => {
      try {
        const response = await apiClient.getCurrentUser();
        return response.user;
      } catch (error) {
        if (error instanceof AuthError) {
          clearAuthState();
        }
        throw error;
      }
    },
    enabled,
    staleTime: 5 * 60 * 1000,
  });
}
