'use client';

import { createContext, useContext, useState, useEffect, useCallback } from 'react';
import { 
  auth, 
  onAuthStateChanged, 
  signInWithGoogle, 
  signInWithGithub, 
  signInWithEmail, 
  signUpWithEmail, 
  signOutUser,
  type User 
} from '@/lib/firebase';
import { apiClient } from '@/lib/api';

interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  loading: boolean;
}

interface AuthContextType extends AuthState {
  signInWithGoogle: () => Promise<void>;
  signInWithGithub: () => Promise<void>;
  signInWithEmail: (email: string, password: string) => Promise<void>;
  signUpWithEmail: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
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
    user: null,
    token: null,
    isAuthenticated: false,
    loading: true,
  });

  // Check if we're in local development mode
  const isLocalMode = process.env.NEXT_PUBLIC_LOCAL_MODE === 'true';

  // Listen for Firebase auth state changes
  useEffect(() => {
    // Handle local development mode - bypass Firebase auth
    if (isLocalMode) {
      // Create mock user matching backend TestUserID
      const mockUser = {
        uid: '0ca69a6f-6ee4-483d-8aaa-d8da89e1f1e3', // Match backend TestUserID
        email: 'test@local.dev',
        displayName: 'Local Test User',
        getIdToken: async () => 'mock-token-for-local-development'
      } as User;

      setAuthState({
        user: mockUser,
        token: 'mock-token-for-local-development',
        isAuthenticated: true,
        loading: false,
      });

      // Set mock token for API client
      apiClient.setToken('mock-token-for-local-development');
      return;
    }

    if (!auth) {
      // Auth not initialized (SSR), set loading to false
      setAuthState(prev => ({ ...prev, loading: false }));
      return;
    }

    const unsubscribe = onAuthStateChanged(auth, async (user) => {
      if (user) {
        try {
          // Get the Firebase ID token
          const token = await user.getIdToken();
          apiClient.setToken(token);
          
          setAuthState({
            user,
            token,
            isAuthenticated: true,
            loading: false,
          });
        } catch (error) {
          console.error('Error getting ID token:', error);
          setAuthState({
            user: null,
            token: null,
            isAuthenticated: false,
            loading: false,
          });
        }
      } else {
        apiClient.clearToken();
        setAuthState({
          user: null,
          token: null,
          isAuthenticated: false,
          loading: false,
        });
      }
    });

    return () => unsubscribe();
  }, [isLocalMode]);

  const handleSignInWithGoogle = useCallback(async () => {
    try {
      await signInWithGoogle();
      // Auth state will be updated by the onAuthStateChanged listener
    } catch (error) {
      console.error('Google sign-in failed:', error);
      throw error;
    }
  }, []);

  const handleSignInWithGithub = useCallback(async () => {
    try {
      await signInWithGithub();
      // Auth state will be updated by the onAuthStateChanged listener
    } catch (error) {
      console.error('GitHub sign-in failed:', error);
      throw error;
    }
  }, []);

  const handleSignInWithEmail = useCallback(async (email: string, password: string) => {
    try {
      await signInWithEmail(email, password);
      // Auth state will be updated by the onAuthStateChanged listener
    } catch (error) {
      console.error('Email sign-in failed:', error);
      throw error;
    }
  }, []);

  const handleSignUpWithEmail = useCallback(async (email: string, password: string) => {
    try {
      await signUpWithEmail(email, password);
      // Auth state will be updated by the onAuthStateChanged listener
    } catch (error) {
      console.error('Email sign-up failed:', error);
      throw error;
    }
  }, []);

  const logout = useCallback(async () => {
    try {
      await signOutUser();
      // Auth state will be updated by the onAuthStateChanged listener
    } catch (error) {
      console.error('Sign-out failed:', error);
      throw error;
    }
  }, []);

  return {
    ...authState,
    signInWithGoogle: handleSignInWithGoogle,
    signInWithGithub: handleSignInWithGithub,
    signInWithEmail: handleSignInWithEmail,
    signUpWithEmail: handleSignUpWithEmail,
    logout,
  };
}