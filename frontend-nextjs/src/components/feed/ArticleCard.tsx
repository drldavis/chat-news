'use client';

import { Article } from '@/types/api';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ArrowTopRightOnSquareIcon, ChatBubbleBottomCenterTextIcon, ShareIcon } from '@heroicons/react/24/outline';
import { formatDistanceToNow } from 'date-fns';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/hooks/useAuth';
import { toast } from 'sonner';

interface ArticleCardProps {
  article: Article;
}

export function ArticleCard({ article }: ArticleCardProps) {
  const router = useRouter();
  const { isAuthenticated } = useAuth();
  const publishedDate = new Date(article.published_at);
  const timeAgo = formatDistanceToNow(publishedDate, { addSuffix: true });

  const handleChatClick = () => {
    if (!isAuthenticated) {
      toast.info('Sign in to chat about this article', {
        description: 'Create an account or sign in to start discussing articles with our AI assistant.',
        action: {
          label: 'Sign In',
          onClick: () => router.push('/'),
        },
        duration: 8000,
      });
      return;
    }
    
    router.push(`/chat?articleId=${article.id}`);
  };

  const handleShareClick = async () => {
    if (navigator.share) {
      try {
        await navigator.share({
          title: article.title,
          text: article.summary,
          url: article.url,
        });
      } catch {
        // User cancelled sharing
      }
    } else {
      // Fallback - copy URL to clipboard
      try {
        await navigator.clipboard.writeText(article.url);
        alert('Article URL copied to clipboard!');
      } catch (err) {
        console.error('Failed to copy URL:', err);
      }
    }
  };

  return (
    <Card className="article-card transition-all duration-200 hover:shadow-md hover:-translate-y-1">
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between gap-4">
          <div className="flex-1 min-w-0">
            <h3 className="text-lg font-semibold leading-6 text-foreground hover:text-primary transition-colors">
              <a 
                href={article.url} 
                target="_blank" 
                rel="noopener noreferrer"
                className="block"
              >
                {article.title}
              </a>
            </h3>
            <div className="flex items-center gap-3 mt-2 text-sm text-muted-foreground">
              <span>by {article.author}</span>
              <span>•</span>
              <span>{timeAgo}</span>
              <Badge variant="secondary" className="text-xs">
                {article.score} points
              </Badge>
            </div>
          </div>
          <Button
            variant="outline"
            size="sm"
            asChild
            className="shrink-0"
          >
            <a 
              href={article.url} 
              target="_blank" 
              rel="noopener noreferrer"
              aria-label="Open article in new tab"
            >
              <ArrowTopRightOnSquareIcon className="h-4 w-4" />
            </a>
          </Button>
        </div>
      </CardHeader>
      
      <CardContent className="pt-0">
        <p className="text-muted-foreground leading-relaxed mb-4">
          {article.summary || 'No summary available.'}
        </p>
        
        <div className="flex items-center gap-2">
          <Button
            variant="default"
            size="sm"
            onClick={handleChatClick}
            className="btn-primary flex items-center gap-2"
          >
            <ChatBubbleBottomCenterTextIcon className="h-4 w-4" />
            Chat about this
          </Button>
          
          <Button
            variant="outline"
            size="sm"
            onClick={handleShareClick}
            className="btn flex items-center gap-2"
          >
            <ShareIcon className="h-4 w-4" />
            Share
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}