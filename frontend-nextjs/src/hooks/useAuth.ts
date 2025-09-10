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
  clearAuthState: () => void;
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

  // Listen for Firebase auth state changes
  useEffect(() => {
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
  }, []);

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

  const clearAuthState = useCallback(() => {
    // Force clear auth state without Firebase signout (for when tokens are persistently invalid)
    apiClient.clearToken();
    setAuthState({
      user: null,
      token: null,
      isAuthenticated: false,
      loading: false,
    });
  }, []);

  return {
    ...authState,
    signInWithGoogle: handleSignInWithGoogle,
    signInWithGithub: handleSignInWithGithub,
    signInWithEmail: handleSignInWithEmail,
    signUpWithEmail: handleSignUpWithEmail,
    logout,
    clearAuthState,
  };
}