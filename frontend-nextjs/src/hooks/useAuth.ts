'use client';

import { createContext, useContext, useState, useCallback } from 'react';
import { apiClient } from '@/lib/api';

interface AuthState {
  token: string | null;
  isAuthenticated: boolean;
}

interface AuthContextType extends AuthState {
  login: (token: string) => void;
  logout: () => void;
  checkLocalBypass: () => Promise<boolean>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export { AuthContext };

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}

export function useAuthProvider() {
  const [authState, setAuthState] = useState<AuthState>({
    token: null,
    isAuthenticated: false,
  });

  const login = useCallback((token: string) => {
    apiClient.setToken(token);
    setAuthState({
      token,
      isAuthenticated: true,
    });
  }, []);

  const logout = useCallback(() => {
    apiClient.clearToken();
    setAuthState({
      token: null,
      isAuthenticated: false,
    });
  }, []);

  const checkLocalBypass = useCallback(async (): Promise<boolean> => {
    try {
      const canAccess = await apiClient.checkApiAccess();
      if (canAccess) {
        login('local-bypass');
        return true;
      }
    } catch (error) {
      console.log('Local bypass check failed:', error);
    }
    return false;
  }, [login]);

  return {
    ...authState,
    login,
    logout,
    checkLocalBypass,
  };
}