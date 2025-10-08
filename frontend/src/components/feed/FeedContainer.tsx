import { useState, useEffect } from 'react';
import { useAuth } from '@/hooks/useAuth';
import { useFeed, useTopStoriesFeed } from '@/hooks/feedHooks';
import { ArticleCard } from './ArticleCard';
import { FeedSkeleton } from './FeedSkeleton';
import { FeedTabs } from './FeedTabs';
import { OnboardingModal } from '@/components/onboarding/OnboardingModal';
import { Button } from '@/components/ui/button';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { ChevronLeftIcon, ChevronRightIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';
import type { FeedTab } from '@/types/feed';

const ARTICLES_PER_PAGE = 10;

interface FeedError {
  message: string;
  status?: number;
}

function isPreferenceVectorError(error: unknown): boolean {
  const feedError = error as FeedError;
  return feedError?.status === 422 ||
    feedError?.message?.toLowerCase().includes('preference');
}

function FeedLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="container mx-auto px-3 pb-4 md:px-4 md:py-8">
      {children}
    </div>
  );
}

// Get tab preference from localStorage with fallback
const getStoredTab = (): FeedTab => {
  if (typeof window === 'undefined') return 'for-you';
  try {
    return (localStorage.getItem('preferred-feed-tab') as FeedTab) || 'for-you';
  } catch {
    return 'for-you';
  }
};

// Save tab preference to localStorage
const saveTabPreference = (tab: FeedTab) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem('preferred-feed-tab', tab);
  } catch {
    // Silently fail if localStorage unavailable
  }
};

export function FeedContainer() {
  const { isAuthenticated } = useAuth();
  const [activeTab, setActiveTab] = useState<FeedTab>(getStoredTab);
  const [currentPage, setCurrentPage] = useState(1);
  const [showOnboarding, setShowOnboarding] = useState(false);

  const offset = (currentPage - 1) * ARTICLES_PER_PAGE;

  // Use the hooks directly with conditional enabling
  const forYouQuery = useFeed({
    limit: ARTICLES_PER_PAGE,
    offset,
    enabled: activeTab === 'for-you'
  });

  const topStoriesQuery = useTopStoriesFeed({
    limit: ARTICLES_PER_PAGE,
    offset,
    enabled: activeTab === 'top-stories'
  });

  // Use the appropriate query based on active tab
  const { data, isLoading, error, refetch } = activeTab === 'for-you' ? forYouQuery : topStoriesQuery;

  const handleTabChange = (tab: FeedTab) => {
    setActiveTab(tab);
    saveTabPreference(tab);
    setCurrentPage(1);
  };

  const handleOnboardingComplete = () => {
    setShowOnboarding(false);
  };

  const handleOnboardingClose = () => {
    setShowOnboarding(false);
  };

  // Automatically show onboarding modal when preference vector is missing (but not if dismissed)
  useEffect(() => {
    const isMissingPreferenceVector = activeTab === 'for-you' && error && isPreferenceVectorError(error);
    if (isMissingPreferenceVector) {
      setShowOnboarding(true);
    }
  }, [activeTab, error]);

  if (!isAuthenticated) {
    return null; // AuthProvider will handle showing login
  }

  const isMissingPreferenceVector = activeTab === 'for-you' && error && isPreferenceVectorError(error);

  const renderContent = () => {
    if (isLoading) {
      return <FeedSkeleton />;
    }

    if (isMissingPreferenceVector) {
      return (
        <div className="text-center py-12">
          <Alert className="max-w-md mx-auto">
            <ExclamationTriangleIcon className="h-4 w-4" />
            <AlertDescription className="space-y-3">
              <p>Finish setting up your personalized feed</p>
              <Button
                onClick={() => setShowOnboarding(true)}
                size="sm"
                className="mt-2"
              >
                Set Up Preferences
              </Button>
            </AlertDescription>
          </Alert>
        </div>
      );
    }

    if (error) {
      return (
        <div className="text-center py-12">
          <Alert variant="destructive" className="max-w-md mx-auto">
            <ExclamationTriangleIcon className="h-4 w-4" />
            <AlertDescription className="flex items-center justify-between">
              <span>Failed to load articles. Please try again.</span>
              <Button
                variant="outline"
                size="sm"
                onClick={() => refetch()}
                className="ml-4"
              >
                Retry
              </Button>
            </AlertDescription>
          </Alert>
        </div>
      );
    }

    if (!data?.articles?.length) {
      return (
        <div className="text-center py-12">
          <p className="text-muted-foreground">No articles available.</p>
        </div>
      );
    }

    return (
      <>
        <div className="grid grid-cols-1 gap-4 md:gap-6 mb-8">
          {data.articles.map((article) => (
            <ArticleCard key={article.id} article={article} />
          ))}
        </div>

        {/* Pagination */}
        {data.total > ARTICLES_PER_PAGE && (
          <div className="flex items-center justify-between">
            <Button
              variant="outline"
              onClick={() => setCurrentPage(prev => Math.max(1, prev - 1))}
              disabled={currentPage === 1}
              className="flex items-center gap-2"
            >
              <ChevronLeftIcon className="h-4 w-4" />
              Previous
            </Button>

            <span className="text-sm text-muted-foreground">
              Page {currentPage} of {Math.ceil(data.total / ARTICLES_PER_PAGE)}
            </span>

            <Button
              variant="outline"
              onClick={() => setCurrentPage(prev => prev + 1)}
              disabled={currentPage >= Math.ceil(data.total / ARTICLES_PER_PAGE)}
              className="flex items-center gap-2"
            >
              Next
              <ChevronRightIcon className="h-4 w-4" />
            </Button>
          </div>
        )}
      </>
    );
  };

  return (
    <FeedLayout>
      <FeedTabs
        activeTab={activeTab}
        onTabChange={handleTabChange}
        className="mb-6"
      />
      {renderContent()}

      <OnboardingModal
        isOpen={showOnboarding}
        onComplete={handleOnboardingComplete}
        onClose={handleOnboardingClose}
      />
    </FeedLayout>
  );
}