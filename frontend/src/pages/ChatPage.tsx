import { useEffect, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useAuth } from '@/hooks/useAuth';
import { apiClient } from '@/lib/api';
import { Article } from '@/types/api';
import { ChatInterface } from '@/components/chat/ChatInterface';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Skeleton } from '@/components/ui/skeleton';
import {
  ArrowLeftIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon
} from '@heroicons/react/24/outline';

interface ChatPageState {
  article: Article | null;
  loading: boolean;
  error: string | null;
}

export default function ChatPage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { user, isAuthenticated, loading: authLoading } = useAuth();
  const [pageState, setPageState] = useState<ChatPageState>({
    article: null,
    loading: true,
    error: null
  });

  const articleId = searchParams.get('articleId');

  useEffect(() => {
    console.log('Chat page useEffect triggered:', {
      articleId,
      authLoading,
      isAuthenticated,
      user: user?.uid
    });

    async function fetchArticle() {
      if (!articleId) {
        console.log('No articleId provided');
        setPageState({
          article: null,
          loading: false,
          error: 'Invalid article ID'
        });
        return;
      }

      try {
        setPageState(prev => ({ ...prev, loading: true, error: null }));

        // Fetch article directly by ID using the new endpoint
        const article = await apiClient.getArticle(articleId);

        setPageState({
          article,
          loading: false,
          error: null
        });
      } catch (error) {
        console.error('Failed to fetch article:', error);

        // Handle specific 404 errors vs general API errors
        const errorMessage = error instanceof Error && error.message.includes('404')
          ? 'Article not found'
          : 'Failed to load article. Please try again.';

        setPageState({
          article: null,
          loading: false,
          error: errorMessage
        });
      }
    }

    if (!authLoading && isAuthenticated) {
      console.log('User authenticated, fetching article');
      fetchArticle();
    } else if (!authLoading && !isAuthenticated) {
      // Redirect to home if not authenticated
      console.log('User not authenticated, redirecting to home');
      navigate('/');
    } else {
      console.log('Still loading auth state');
    }
  }, [articleId, authLoading, isAuthenticated, navigate, user?.uid]);

  const handleRetry = () => {
    setPageState(prev => ({ ...prev, loading: true, error: null }));
    // Re-trigger the useEffect by updating a dependency
    window.location.reload();
  };

  const handleBackToFeed = () => {
    navigate('/');
  };

  // Show loading while auth is initializing
  if (authLoading) {
    return (
      <div className="h-screen bg-background flex items-center justify-center overflow-hidden">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      </div>
    );
  }

  // Show loading while article is fetching
  if (pageState.loading) {
    return (
      <div className="h-screen bg-background flex flex-col overflow-hidden">
        <div className="container mx-auto px-4 py-4 flex-shrink-0">
          <div className="flex items-center gap-4 mb-4">
            <Skeleton className="h-10 w-10" />
            <Skeleton className="h-6 w-32" />
          </div>
        </div>

        <div className="flex-1 container mx-auto px-4 pb-4 min-h-0 space-y-4">
          <Card className="mb-4">
            <CardHeader>
              <Skeleton className="h-6 w-3/4 mb-2" />
              <Skeleton className="h-4 w-1/2" />
            </CardHeader>
            <CardContent>
              <Skeleton className="h-4 w-full mb-2" />
              <Skeleton className="h-4 w-2/3" />
            </CardContent>
          </Card>

          <Card className="flex-1">
            <CardHeader>
              <Skeleton className="h-5 w-48" />
            </CardHeader>
            <CardContent className="space-y-4">
              <Skeleton className="h-20 w-64" />
              <Skeleton className="h-20 w-64 ml-auto" />
              <Skeleton className="h-20 w-64" />
            </CardContent>
          </Card>
        </div>
      </div>
    );
  }

  // Show error state
  if (pageState.error) {
    return (
      <div className="h-screen bg-background flex flex-col overflow-hidden">
        <div className="container mx-auto px-4 py-3 md:py-4 flex-shrink-0">
          <div className="flex items-center gap-4 md:mb-4">
            <Button
              variant="outline"
              size="sm"
              onClick={handleBackToFeed}
              className="flex items-center gap-2"
            >
              <ArrowLeftIcon className="h-4 w-4" />
              Back to Feed
            </Button>
          </div>
        </div>

        <div className="flex-1 container mx-auto px-4 pb-4 min-h-0 flex items-center justify-center">
          <Alert variant="destructive" className="max-w-md">
            <ExclamationTriangleIcon className="h-4 w-4" />
            <AlertDescription className="flex items-center justify-between">
              <span>{pageState.error}</span>
              <Button
                variant="outline"
                size="sm"
                onClick={handleRetry}
                className="ml-4"
              >
                <ArrowPathIcon className="h-4 w-4 mr-2" />
                Retry
              </Button>
            </AlertDescription>
          </Alert>
        </div>
      </div>
    );
  }

  // Render chat interface
  if (pageState.article) {
    return (
      <div className="h-screen bg-background flex flex-col overflow-hidden">
        <div className="container mx-auto px-4 py-3 md:py-4 flex-shrink-0">
          {/* Navigation Header */}
          <div className="flex items-center gap-4 md:mb-4">
            <Button
              variant="outline"
              size="sm"
              onClick={handleBackToFeed}
              className="flex items-center gap-2"
            >
              <ArrowLeftIcon className="h-4 w-4" />
              Back to Feed
            </Button>
          </div>
        </div>

        {/* Chat Interface - takes remaining height */}
        <div className="flex-1 container mx-auto px-4 pb-4 min-h-0">
          <ChatInterface
            article={pageState.article}
            userId={user?.uid}
            className="h-full"
          />
        </div>
      </div>
    );
  }

  // Fallback - should not reach here
  return null;
}