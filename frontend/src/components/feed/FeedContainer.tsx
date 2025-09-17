
import { useState } from 'react';
import { useAuth } from '@/hooks/useAuth';
import { useFeed } from '@/hooks/useArticles';
import { ArticleCard } from './ArticleCard';
import { FeedSkeleton } from './FeedSkeleton';
import { Button } from '@/components/ui/button';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { ChevronLeftIcon, ChevronRightIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';


export function FeedContainer() {
  const { isAuthenticated } = useAuth();
  const [currentPage, setCurrentPage] = useState(1);
  const articlesPerPage = 10;
  
  const offset = (currentPage - 1) * articlesPerPage;
  
  const { data: feedData, isLoading, error, refetch } = useFeed(
    { limit: articlesPerPage, offset }
  );

  const displayData = feedData;

  if (!isAuthenticated) {
    return null; // AuthProvider will handle showing login
  }

  if (isLoading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <FeedSkeleton />
      </div>
    );
  }

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <Alert variant="destructive">
          <ExclamationTriangleIcon className="h-4 w-4" />
          <AlertDescription>
            Failed to load articles: {(error as Error).message}
            <Button 
              variant="outline" 
              size="sm" 
              onClick={() => refetch()}
              className="ml-2"
            >
              Try Again
            </Button>
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  if (!displayData || !displayData.articles || !displayData.articles.length) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center py-12">
          <p className="text-muted-foreground">No articles found.</p>
          <Button 
            variant="outline" 
            onClick={() => refetch()}
            className="mt-4"
          >
            Refresh
          </Button>
        </div>
      </div>
    );
  }

  const totalPages = Math.ceil(displayData.total / articlesPerPage);
  const showPagination = totalPages > 1;

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="space-y-6">
        {displayData.articles.map((article) => (
          <ArticleCard key={article.id} article={article} enableHoverEffects={true} />
        ))}
      </div>

      {showPagination && (
        <div className="flex items-center justify-center gap-4 mt-8">
          <Button
            variant="outline"
            size="sm"
            onClick={() => setCurrentPage(p => Math.max(1, p - 1))}
            disabled={currentPage === 1}
            className="flex items-center gap-2"
          >
            <ChevronLeftIcon className="h-4 w-4" />
            Previous
          </Button>
          
          <span className="text-sm text-muted-foreground">
            Page {currentPage} of {totalPages}
          </span>
          
          <Button
            variant="outline"
            size="sm"
            onClick={() => setCurrentPage(p => Math.min(totalPages, p + 1))}
            disabled={currentPage === totalPages}
            className="flex items-center gap-2"
          >
            Next
            <ChevronRightIcon className="h-4 w-4" />
          </Button>
        </div>
      )}
    </div>
  );
}