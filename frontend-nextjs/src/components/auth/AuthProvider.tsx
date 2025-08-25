'use client';

import React from 'react';
import { AuthContext, useAuth, useAuthProvider } from '@/hooks/useAuth';

function AuthChecker({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, loading } = useAuth();

  // Show loading spinner while Firebase is initializing
  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
      </div>
    );
  }

  return <>{children}</>;
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const authValue = useAuthProvider();

  return (
    <AuthContext.Provider value={authValue}>
      <AuthChecker>
        {children}
      </AuthChecker>
    </AuthContext.Provider>
  );
}