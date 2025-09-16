
import { useEffect, useRef } from 'react';
import { Article } from '@/types/api';
import { useChatWebSocket } from '@/hooks/useChatWebSocket';
import { MessageBubble } from './MessageBubble';
import { ChatInput } from './ChatInput';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { ArrowTopRightOnSquareIcon, ChatBubbleBottomCenterTextIcon } from '@heroicons/react/24/outline';
import { cn } from '@/lib/utils';

interface ChatInterfaceProps {
  article: Article;
  userId?: string;
  className?: string;
}

export function ChatInterface({ article, userId, className }: ChatInterfaceProps) {
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const { messages, sendMessage, isConnected } = useChatWebSocket({
    articleId: article.id,
    userId
  });

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const handleSendMessage = (message: string) => {
    sendMessage(message);
  };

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


      {/* Messages Container */}
      <Card className="flex-1 flex flex-col overflow-hidden">
        <CardHeader className="shrink-0 py-3 border-b">
          <div className="flex items-center gap-2">
            <ChatBubbleBottomCenterTextIcon className="h-5 w-5 text-primary" />
            <h2 className="text-base font-medium">
              Chat about this article
            </h2>
          </div>
        </CardHeader>

        {/* Messages List */}
        <CardContent className="flex-1 overflow-y-auto p-4 space-y-4">
          {messages.length > 0 ? (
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
          placeholder={isConnected ? "Ask a question about this article..." : "Connecting to chat..."}
          disabled={!isConnected}
        />
      </Card>
    </div>
  );
}