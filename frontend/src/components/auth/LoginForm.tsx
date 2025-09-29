
import { useEffect, useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import { useAuth } from '@/hooks/useAuth';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';

const passwordRequirementChecks: Array<{ label: string; test: (value: string) => boolean }> = [
  {
    label: 'At least 8 characters',
    test: (value: string) => value.length >= 8,
  },
  {
    label: 'Contains an uppercase letter',
    test: (value: string) => /[A-Z]/.test(value),
  },
  {
    label: 'Contains a lowercase letter',
    test: (value: string) => /[a-z]/.test(value),
  },
  {
    label: 'Contains a number',
    test: (value: string) => /\d/.test(value),
  },
];

const doesPasswordMeetRequirements = (value: string) =>
  passwordRequirementChecks.every(({ test }) => test(value));

export function LoginForm() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState('');

  const resetError = () => {
    if (error) {
      setError('');
    }
  };

  const passwordRequirements = useMemo(
    () =>
      passwordRequirementChecks.map(({ label, test }) => ({
        label,
        isMet: test(password),
      })),
    [password]
  );

  const isPasswordValid = useMemo(
    () => passwordRequirementChecks.every(({ test }) => test(password)),
    [password]
  );
  const passwordsMatch = password === confirmPassword && password.length > 0;

  useEffect(() => {
    if (typeof window === 'undefined') {
      return;
    }

    const syncFieldsFromDom = () => {
      const signInEmailInput = document.getElementById('signin-email') as HTMLInputElement | null;
      const signInPasswordInput = document.getElementById('signin-password') as HTMLInputElement | null;
      const signUpEmailInput = document.getElementById('signup-email') as HTMLInputElement | null;
      const signUpPasswordInput = document.getElementById('signup-password') as HTMLInputElement | null;
      const signUpConfirmInput = document.getElementById('signup-confirm-password') as HTMLInputElement | null;

      if (signInEmailInput?.value) {
        setEmail(signInEmailInput.value);
      } else if (signUpEmailInput?.value) {
        setEmail(signUpEmailInput.value);
      }

      if (signInPasswordInput?.value) {
        setPassword(signInPasswordInput.value);
      } else if (signUpPasswordInput?.value) {
        setPassword(signUpPasswordInput.value);
      }

      if (signUpConfirmInput?.value) {
        setConfirmPassword(signUpConfirmInput.value);
      }
    };

    const timeouts = [0, 200, 1000].map((delay) => window.setTimeout(syncFieldsFromDom, delay));

    return () => {
      timeouts.forEach((timeoutId) => window.clearTimeout(timeoutId));
    };
  }, []);

  const { 
    signInWithGoogle, 
    signInWithGithub, 
    signInWithEmail, 
    signUpWithEmail
  } = useAuth();

  const handleGoogleSignIn = async () => {
    setIsLoading(true);
    setError('');
    try {
      await signInWithGoogle();
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Google sign-in failed');
    } finally {
      setIsLoading(false);
    }
  };

  const handleGithubSignIn = async () => {
    setIsLoading(true);
    setError('');
    try {
      await signInWithGithub();
    } catch (error) {
      setError(error instanceof Error ? error.message : 'GitHub sign-in failed');
    } finally {
      setIsLoading(false);
    }
  };

  const handleEmailSignIn = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const formData = new FormData(event.currentTarget);
    const formEmail = (formData.get('email') as string | null)?.trim() ?? '';
    const formPassword = (formData.get('password') as string | null)?.trim() ?? '';

    if (!formEmail || !formPassword) return;

    setEmail(formEmail);
    setPassword(formPassword);

    setIsLoading(true);
    setError('');
    try {
      await signInWithEmail(formEmail, formPassword);
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Email sign-in failed');
    } finally {
      setIsLoading(false);
    }
  };

  const handleEmailSignUp = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const formData = new FormData(event.currentTarget);
    const formEmail = (formData.get('email') as string | null)?.trim() ?? '';
    const formPassword = (formData.get('new-password') as string | null)?.trim() ?? '';
    const formConfirmPassword = (formData.get('confirm-password') as string | null)?.trim() ?? '';

    if (!formEmail || !formPassword) return;

    setEmail(formEmail);
    setPassword(formPassword);
    setConfirmPassword(formConfirmPassword);

    if (!doesPasswordMeetRequirements(formPassword)) {
      setError('Password does not meet the requirements');
      return;
    }

    if (formPassword !== formConfirmPassword) {
      setError('Passwords do not match');
      return;
    }

    setIsLoading(true);
    setError('');
    try {
      await signUpWithEmail(formEmail, formPassword);
      setConfirmPassword('');
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Account creation failed');
    } finally {
      setIsLoading(false);
    }
  };


  return (
    <div className="flex items-center justify-center min-h-screen bg-background">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <CardTitle className="text-2xl font-bold">ChatNews</CardTitle>
          <CardDescription>
            Your personalized news feed from Hacker News
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* OAuth Providers */}
          <div className="space-y-3">
            <Button 
              onClick={handleGoogleSignIn}
              disabled={isLoading}
              variant="outline"
              className="w-full"
            >
              <svg className="w-4 h-4 mr-2" viewBox="0 0 24 24">
                <path fill="currentColor" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                <path fill="currentColor" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                <path fill="currentColor" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
                <path fill="currentColor" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
              </svg>
              Continue with Google
            </Button>
            
            <Button 
              onClick={handleGithubSignIn}
              disabled={isLoading}
              variant="outline"
              className="w-full"
            >
              <svg className="w-4 h-4 mr-2" fill="currentColor" viewBox="0 0 24 24">
                <path d="M12 0C5.374 0 0 5.373 0 12 0 17.302 3.438 21.8 8.207 23.387c.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23A11.509 11.509 0 0112 5.803c1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576C20.566 21.797 24 17.3 24 12c0-6.627-5.373-12-12-12z"/>
              </svg>
              Continue with GitHub
            </Button>
          </div>

          <Separator className="my-4" />

          {/* Email Auth Tabs */}
          <Tabs defaultValue="signin" className="w-full">
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="signin">Sign In</TabsTrigger>
              <TabsTrigger value="signup">Sign Up</TabsTrigger>
            </TabsList>
            
            <TabsContent value="signin">
              <form onSubmit={handleEmailSignIn} className="space-y-3" data-auth="signin">
                <Input
                  id="signin-email"
                  name="email"
                  type="email"
                  placeholder="Email"
                  value={email}
                  onChange={(e) => {
                    setEmail(e.target.value);
                    resetError();
                  }}
                  required
                  disabled={isLoading}
                  autoComplete="email"
                />
                <Input
                  id="signin-password"
                  name="password"
                  type="password"
                  placeholder="Password"
                  value={password}
                  onChange={(e) => {
                    setPassword(e.target.value);
                    resetError();
                  }}
                  required
                  disabled={isLoading}
                  autoComplete="current-password"
                />
                <Button 
                  type="submit" 
                  className="w-full" 
                  disabled={isLoading || !email.trim() || !password.trim()}
                >
                  {isLoading ? 'Signing In...' : 'Sign In'}
                </Button>
              </form>
            </TabsContent>
            
            <TabsContent value="signup">
              <form onSubmit={handleEmailSignUp} className="space-y-3" data-auth="signup">
                <Input
                  id="signup-email"
                  name="email"
                  type="email"
                  placeholder="Email"
                  value={email}
                  onChange={(e) => {
                    setEmail(e.target.value);
                    resetError();
                  }}
                  required
                  disabled={isLoading}
                  autoComplete="email"
                />
                <Input
                  id="signup-password"
                  name="new-password"
                  type="password"
                  placeholder="Password"
                  value={password}
                  onChange={(e) => {
                    setPassword(e.target.value);
                    resetError();
                  }}
                  required
                  minLength={8}
                  disabled={isLoading}
                  autoComplete="new-password"
                />
                <Input
                  id="signup-confirm-password"
                  name="confirm-password"
                  type="password"
                  placeholder="Confirm password"
                  value={confirmPassword}
                  onChange={(e) => {
                    setConfirmPassword(e.target.value);
                    resetError();
                  }}
                  required
                  disabled={isLoading}
                  autoComplete="new-password"
                />
                {confirmPassword.length > 0 && !passwordsMatch && (
                  <p className="text-sm text-destructive">Passwords do not match.</p>
                )}
                <div className="rounded-md border bg-muted/40 p-3 text-sm">
                  <p className="mb-2 font-medium text-foreground">Password requirements</p>
                  <ul className="space-y-1">
                    {passwordRequirements.map((requirement) => (
                      <li
                        key={requirement.label}
                        className={
                          requirement.isMet
                            ? 'text-emerald-600'
                            : 'text-muted-foreground'
                        }
                      >
                        {requirement.label}
                      </li>
                    ))}
                  </ul>
                </div>
                <Button
                  type="submit"
                  className="w-full"
                  disabled={
                    isLoading ||
                    !email.trim() ||
                    !isPasswordValid ||
                    !confirmPassword.trim() ||
                    !passwordsMatch
                  }
                >
                  {isLoading ? 'Creating Account...' : 'Create Account'}
                </Button>
              </form>
            </TabsContent>
          </Tabs>

          {error && (
            <div className="mt-4 text-sm text-destructive text-center">
              {error}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
