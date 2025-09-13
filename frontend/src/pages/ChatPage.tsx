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
  console.log('ChatPage: Vite version - query params working!');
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
        
        // For now, we'll need to fetch the article through the feed endpoint
        // In a future iteration, we could add a direct article endpoint
        const feedResponse = await apiClient.getFeed({ limit: 100 });
        const article = feedResponse.articles.find(a => a.id === articleId);
        
        if (!article) {
          setPageState({
            article: null,
            loading: false,
            error: 'Article not found'
          });
          return;
        }

        setPageState({
          article,
          loading: false,
          error: null
        });
      } catch (error) {
        console.error('Failed to fetch article:', error);
        setPageState({
          article: null,
          loading: false,
          error: 'Failed to load article. Please try again.'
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
      <div className="min-h-screen bg-background">
        <div className="container mx-auto px-4 py-8 max-w-4xl">
          <div className="flex items-center justify-center h-64">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
          </div>
        </div>
      </div>
    );
  }

  // Show loading while article is fetching
  if (pageState.loading) {
    return (
      <div className="min-h-screen bg-background">
        <div className="container mx-auto px-4 py-8 max-w-4xl">
          <div className="flex items-center gap-4 mb-6">
            <Skeleton className="h-10 w-10" />
            <Skeleton className="h-6 w-32" />
          </div>
          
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

          <Card className="h-96">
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
      <div className="min-h-screen bg-background">
        <div className="container mx-auto px-4 py-8 max-w-4xl">
          <div className="flex items-center gap-4 mb-6">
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

          <Alert variant="destructive">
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
      <div className="min-h-screen bg-background">
        <div className="container mx-auto px-4 py-8 max-w-4xl">
          {/* Navigation Header */}
          <div className="flex items-center gap-4 mb-6">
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

          {/* Chat Interface */}
          <div className="h-[calc(100vh-12rem)]">
            <ChatInterface
              article={pageState.article}
              userId={user?.uid}
              className="h-full"
            />
          </div>
        </div>
      </div>
    );
  }

  // Fallback - should not reach here
  return null;
}