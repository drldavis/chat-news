'use client';

import { useEffect, useState } from 'react';
import { AuthContext, useAuth, useAuthProvider } from '@/hooks/useAuth';

function AuthChecker({ children }: { children: React.ReactNode }) {
  const { checkLocalBypass, isAuthenticated } = useAuth();
  const [isChecking, setIsChecking] = useState(true);

  useEffect(() => {
    async function initAuth() {
      // Try local bypass first (for development)
      await checkLocalBypass();
      setIsChecking(false);
    }

    if (!isAuthenticated) {
      initAuth();
    } else {
      setIsChecking(false);
    }
  }, [checkLocalBypass, isAuthenticated]);

  if (isChecking) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-foreground"></div>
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