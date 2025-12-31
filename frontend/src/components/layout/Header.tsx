import { useState } from 'react';
import { useAuth } from '@/hooks/useAuth';
import { useBillingActions } from '@/hooks/useBillingActions';
import { useCurrentUser } from '@/hooks/useCurrentUser';
import { Button } from '@/components/ui/button';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { ThemeSwitcher } from '@/components/ui/theme-switcher';
import { UpgradeModal } from '@/components/billing/UpgradeModal';

export function Header() {
  const { logout, user } = useAuth();
  const [showUpgrade, setShowUpgrade] = useState(false);
  const { data: currentUser, isLoading: isUserLoading } = useCurrentUser(Boolean(user));
  const { openBillingPortal, isPortalLoading } = useBillingActions();

  const hasActiveSubscription = Boolean(
    currentUser &&
    currentUser.plan_tier !== 'free' &&
    currentUser.plan_status !== 'canceled'
  );

  const getUserDisplayName = () => {
    if (user?.displayName) return user.displayName;
    if (user?.email) return user.email.split('@')[0];
    return 'User';
  };

  const getUserInitials = () => {
    const name = getUserDisplayName();
    return name.split(' ').map(n => n[0]).join('').toUpperCase().slice(0, 2);
  };

  const buildFeedbackLink = () => {
    if (import.meta.env.VITE_FEEDBACK_URL) {
      return import.meta.env.VITE_FEEDBACK_URL;
    }

    const recipient = import.meta.env.VITE_FEEDBACK_RECIPIENT || 'feedback@example.com';

    const params = new URLSearchParams({
      subject: 'ChatNews feedback',
      body: [
        `User: ${getUserDisplayName()}`,
        user?.email ? `Email: ${user.email}` : null,
        typeof window !== 'undefined' ? `Page: ${window.location.href}` : null,
        '',
        'Feedback:'
      ].filter(Boolean).join('\n')
    });

    return `mailto:${recipient}?${params.toString()}`;
  };

  return (
    <header className="header border-b bg-background border-border">
      <div className="container mx-auto px-4 py-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-4">
            <h1 className="text-2xl font-bold text-foreground">ChatNews</h1>
            <img
              src="/favicon.ico"
              alt="ChatNews icon"
              className="h-8 w-8"
            />
          </div>
          
          <div className="flex items-center space-x-4">
            <ThemeSwitcher />
            <Button
              variant="outline"
              size="sm"
              onClick={() => window.location.reload()}
            >
              Refresh
            </Button>
            <Button
              asChild
              variant="outline"
              size="sm"
            >
              <a
                href={buildFeedbackLink()}
                target="_blank"
                rel="noreferrer"
              >
                Feedback
              </a>
            </Button>
            {user && !isUserLoading && !hasActiveSubscription && (
              <Button
                size="sm"
                className="btn-primary"
                onClick={() => setShowUpgrade(true)}
              >
                Upgrade
              </Button>
            )}
            
            {user ? (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" className="relative h-8 w-8 rounded-full">
                    <Avatar className="h-8 w-8">
                      <AvatarImage src={user.photoURL || undefined} alt={getUserDisplayName()} />
                      <AvatarFallback className="text-xs">
                        {getUserInitials()}
                      </AvatarFallback>
                    </Avatar>
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuLabel>
                    <div className="flex flex-col space-y-1">
                      <p className="text-sm font-medium leading-none">{getUserDisplayName()}</p>
                      {user.email && (
                        <p className="text-xs leading-none text-muted-foreground">
                          {user.email}
                        </p>
                      )}
                    </div>
                  </DropdownMenuLabel>
                  <DropdownMenuSeparator />
                  {hasActiveSubscription && (
                    <DropdownMenuItem
                      onClick={openBillingPortal}
                      disabled={isPortalLoading}
                    >
                      {isPortalLoading ? 'Opening billing...' : 'Manage billing'}
                    </DropdownMenuItem>
                  )}
                  {hasActiveSubscription && <DropdownMenuSeparator />}
                  <DropdownMenuItem onClick={logout}>
                    Sign out
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                onClick={logout}
              >
                Logout
              </Button>
            )}
          </div>
        </div>
      </div>

      <UpgradeModal open={showUpgrade} onOpenChange={setShowUpgrade} />
    </header>
  );
}
