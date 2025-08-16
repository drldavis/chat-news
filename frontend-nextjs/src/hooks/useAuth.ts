'use client';

import { createContext, useContext, useState, useCallback } from 'react';
import { apiClient } from '@/lib/api';

interface AuthState {
  token: string | null;
  isDemo: boolean;
  isAuthenticated: boolean;
}

interface AuthContextType extends AuthState {
  login: (token: string, isDemo?: boolean) => void;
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
    isDemo: false,
    isAuthenticated: false,
  });

  const login = useCallback((token: string, isDemo: boolean = false) => {
    apiClient.setToken(token, isDemo);
    setAuthState({
      token,
      isDemo,
      isAuthenticated: true,
    });
  }, []);

  const logout = useCallback(() => {
    apiClient.clearToken();
    setAuthState({
      token: null,
      isDemo: false,
      isAuthenticated: false,
    });
  }, []);

  const checkLocalBypass = useCallback(async (): Promise<boolean> => {
    try {
      const canAccess = await apiClient.checkApiAccess();
      if (canAccess) {
        login('local-bypass', false);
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