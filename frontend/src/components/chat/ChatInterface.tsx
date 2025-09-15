
import { useEffect, useRef, useState } from 'react';
import { Article, ChatMessage } from '@/types/api';
import { useChatWebSocket } from '@/hooks/useChatWebSocket';
import { MessageBubble } from './MessageBubble';
import { ChatInput } from './ChatInput';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { 
  ArrowTopRightOnSquareIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon,
  ChatBubbleBottomCenterTextIcon 
} from '@heroicons/react/24/outline';
import { cn } from '@/lib/utils';

interface ChatInterfaceProps {
  article: Article;
  userId?: string;
  className?: string;
}

export function ChatInterface({ article, userId, className }: ChatInterfaceProps) {
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const [previousResponseId, setPreviousResponseId] = useState<string>('');
  const [isLoadingHistory, setIsLoadingHistory] = useState(true);

  const {
    connectionState,
    messages,
    sendMessage,
    requestHistory,
    connect
  } = useChatWebSocket({
    articleId: article.id,
    userId,
    onMessage: (message: ChatMessage) => {
      // Extract response ID from assistant messages for conversation threading
      if (message.role === 'assistant') {
        // In a real implementation, this would come from the WebSocket response
        // For now, we'll use the message ID as a placeholder
        setPreviousResponseId(message.id);
      }
    },
    onHistory: (historyMessages: ChatMessage[]) => {
      setIsLoadingHistory(false);
      // Find the latest assistant message to get the last response ID
      const lastAssistant = [...historyMessages]
        .reverse()
        .find(msg => msg.role === 'assistant');
      if (lastAssistant) {
        setPreviousResponseId(lastAssistant.id);
      }
    },
    onError: (error: string) => {
      console.error('Chat error:', error);
      setIsLoadingHistory(false);
    }
  });

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  // Request chat history when connected
  useEffect(() => {
    if (connectionState === 'connected') {
      setIsLoadingHistory(true);
      
      // Use a flag to prevent duplicate requests
      let cancelled = false;
      
      const loadHistory = async () => {
        try {
          if (!cancelled) {
            await requestHistory();
          }
        } catch (error) {
          console.error('History request failed:', error);
        } finally {
          if (!cancelled) {
            setIsLoadingHistory(false);
          }
        }
      };
      
      loadHistory();
      
      // Fallback timeout in case history response never comes
      const timeout = setTimeout(() => {
        if (!cancelled) {
          setIsLoadingHistory(false);
        }
      }, 3000);
      
      return () => {
        cancelled = true;
        clearTimeout(timeout);
      };
    }
  }, [connectionState, requestHistory]);

  const handleSendMessage = async (message: string) => {
    await sendMessage(message, previousResponseId);
  };

  const handleRetryConnection = () => {
    connect();
  };

  const isConnected = connectionState === 'connected';
  const isConnecting = connectionState === 'connecting';
  const hasError = connectionState === 'error';

  return (
    <div className={cn('flex flex-col h-full', className)}>
      {/* Article Header */}
      <Card className="shrink-0 mb-4">
        <CardHeader className="pb-3">
          <div className="flex items-start justify-between gap-4">
            <div className="flex-1 min-w-0">
              <h1 className="text-lg font-semibold leading-6 text-foreground">
                {article.title}
              </h1>
              <div className="flex items-center gap-3 mt-2 text-sm text-muted-foreground">
                <span>by {article.author}</span>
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
                <ArrowTopRightOnSquareIcon className="h-4 w-4 mr-2" />
                Read Article
              </a>
            </Button>
          </div>
        </CardHeader>
        {article.summary && (
          <CardContent className="pt-0">
            <p className="text-sm text-muted-foreground leading-relaxed">
              {article.summary}
            </p>
          </CardContent>
        )}
      </Card>

      {/* Connection Status */}
      {hasError && (
        <Alert className="mb-4" variant="destructive">
          <ExclamationTriangleIcon className="h-4 w-4" />
          <AlertDescription className="flex items-center justify-between">
            <span>Failed to connect to chat server</span>
            <Button
              variant="outline"
              size="sm"
              onClick={handleRetryConnection}
              className="ml-2"
            >
              <ArrowPathIcon className="h-4 w-4 mr-2" />
              Retry
            </Button>
          </AlertDescription>
        </Alert>
      )}

      {isConnecting && (
        <Alert className="mb-4">
          <ArrowPathIcon className="h-4 w-4 animate-spin" />
          <AlertDescription>
            Connecting to chat server...
          </AlertDescription>
        </Alert>
      )}

      {/* Messages Container */}
      <Card className="flex-1 flex flex-col overflow-hidden">
        <CardHeader className="shrink-0 py-3 border-b">
          <div className="flex items-center gap-2">
            <ChatBubbleBottomCenterTextIcon className="h-5 w-5 text-primary" />
            <h2 className="text-base font-medium">
              Chat about this article
            </h2>
            <div className={cn(
              'ml-auto h-2 w-2 rounded-full',
              isConnected ? 'bg-green-500' : 'bg-gray-400'
            )} />
          </div>
        </CardHeader>

        {/* Messages List */}
        <CardContent className="flex-1 overflow-y-auto p-4 space-y-4">
          {isLoadingHistory && messages.length === 0 ? (
            <div className="space-y-4">
              {[...Array(3)].map((_, i) => (
                <div key={i} className={cn(
                  'flex gap-3',
                  i % 2 === 0 ? 'justify-start' : 'justify-end'
                )}>
                  <Skeleton className="h-8 w-8 rounded-full shrink-0" />
                  <div className="space-y-2">
                    <Skeleton className="h-20 w-64" />
                    <Skeleton className="h-3 w-16" />
                  </div>
                </div>
              ))}
            </div>
          ) : messages.length > 0 ? (
            <>
              {messages.map((message, index) => (
                <MessageBubble
                  key={`${message.id}-${index}`}
                  message={message}
                />
              ))}
              <div ref={messagesEndRef} />
            </>
          ) : (
            <div className="flex flex-col items-center justify-center h-full text-center space-y-4">
              <ChatBubbleBottomCenterTextIcon className="h-12 w-12 text-muted-foreground" />
              <div>
                <h3 className="text-lg font-medium text-foreground">
                  Start a conversation
                </h3>
                <p className="text-muted-foreground">
                  Ask questions about this article and I&apos;ll help you understand it better.
                </p>
              </div>
            </div>
          )}
        </CardContent>

        {/* Chat Input */}
        <ChatInput
          onSendMessage={handleSendMessage}
          disabled={!isConnected}
          placeholder={
            isConnected 
              ? "Ask a question about this article..."
              : "Connecting to chat..."
          }
        />
      </Card>
    </div>
  );
}