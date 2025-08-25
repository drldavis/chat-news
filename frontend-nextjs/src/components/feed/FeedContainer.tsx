'use client';

import { useState } from 'react';
import { useAuth } from '@/hooks/useAuth';
import { useFeed } from '@/hooks/useArticles';
import { ArticleCard } from './ArticleCard';
import { FeedSkeleton } from './FeedSkeleton';
import { Button } from '@/components/ui/button';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { ChevronLeftIcon, ChevronRightIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';

// Demo data generator (same as vanilla JS version)
const generateDemoFeed = (offset: number, limit: number) => {
  const demoArticles = [
    {
      id: '1',
      external_id: '1',
      title: 'Show HN: I built a tool that converts any website into a JSON API',
      url: 'https://example.com/website-to-api',
      content: 'Full content...',
      summary: 'A new service that automatically generates REST APIs from any website by analyzing its structure and content. It handles dynamic content, forms, and even provides webhook capabilities.',
      analysis: 'Technical analysis...',
      author: 'apibuilder',
      score: 342,
      published_at: '2025-01-15T10:30:00Z',
      created_at: '2025-01-15T10:30:00Z',
      updated_at: '2025-01-15T10:30:00Z',
    },
    {
      id: '2',
      external_id: '2',
      title: 'The Hidden Costs of Microservices: A 5-Year Retrospective',
      url: 'https://example.com/microservices-costs',
      content: 'Full content...',
      summary: 'After 5 years of running microservices in production, we\'ve learned some hard lessons about operational complexity, debugging challenges, and the true cost of distributed systems.',
      analysis: 'Business analysis...',
      author: 'devops_veteran',
      score: 598,
      published_at: '2025-01-15T09:15:00Z',
      created_at: '2025-01-15T09:15:00Z',
      updated_at: '2025-01-15T09:15:00Z',
    },
    {
      id: '3',
      external_id: '3',
      title: 'SQLite is all you need for most applications',
      url: 'https://example.com/sqlite-enough',
      content: 'Full content...',
      summary: 'A deep dive into why SQLite can handle much more traffic than most people think. Covers performance benchmarks, scaling strategies, and real-world case studies.',
      analysis: 'Technical analysis...',
      author: 'db_engineer',
      score: 756,
      published_at: '2025-01-15T08:45:00Z',
      created_at: '2025-01-15T08:45:00Z',
      updated_at: '2025-01-15T08:45:00Z',
    },
    {
      id: '4',
      external_id: '4',
      title: 'Ask HN: What are the best practices for API versioning?',
      url: 'https://example.com/api-versioning',
      content: 'Full content...',
      summary: 'Community discussion about different approaches to API versioning, including semantic versioning, date-based versions, and backward compatibility strategies.',
      analysis: 'Community analysis...',
      author: 'api_designer',
      score: 123,
      published_at: '2025-01-15T07:20:00Z',
      created_at: '2025-01-15T07:20:00Z',
      updated_at: '2025-01-15T07:20:00Z',
    },
    {
      id: '5',
      external_id: '5',
      title: 'Why I switched from React to Svelte and never looked back',
      url: 'https://example.com/react-to-svelte',
      content: 'Full content...',
      summary: 'A frontend developer\'s journey from React to Svelte, covering performance improvements, developer experience, and lessons learned during the migration.',
      analysis: 'Technical analysis...',
      author: 'frontend_dev',
      score: 445,
      published_at: '2025-01-15T06:00:00Z',
      created_at: '2025-01-15T06:00:00Z',
      updated_at: '2025-01-15T06:00:00Z',
    }
  ];

  // Simulate more articles for pagination
  const allArticles: typeof demoArticles = [];
  for (let i = 0; i < 25; i++) {
    demoArticles.forEach((article, index) => {
      allArticles.push({
        ...article,
        id: `${i}-${index}`,
        external_id: `${i}-${index}`,
        title: `${article.title} (Page ${Math.floor(i/5) + 1})`,
        score: article.score + Math.floor(Math.random() * 100)
      });
    });
  }

  const articles = allArticles.slice(offset, offset + limit);

  return {
    articles,
    total: allArticles.length,
    offset,
    limit,
    has_more: offset + limit < allArticles.length
  };
};

export function FeedContainer() {
  const { isAuthenticated, isDemo } = useAuth();
  const [currentPage, setCurrentPage] = useState(1);
  const articlesPerPage = 10;
  
  const offset = (currentPage - 1) * articlesPerPage;
  
  const { data: feedData, isLoading, error, refetch } = useFeed(
    isDemo ? {} : { limit: articlesPerPage, offset }
  );

  // Use demo data if in demo mode
  const displayData = isDemo 
    ? generateDemoFeed(offset, articlesPerPage)
    : feedData;

  if (!isAuthenticated) {
    return null; // AuthProvider will handle showing login
  }

  if (isLoading && !isDemo) {
    return (
      <div className="container mx-auto px-4 py-8">
        <FeedSkeleton />
      </div>
    );
  }

  if (error && !isDemo) {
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

  if (!displayData || !displayData.articles.length) {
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
          <ArticleCard key={article.id} article={article} />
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