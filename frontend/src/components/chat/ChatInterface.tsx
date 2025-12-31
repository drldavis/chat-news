
import { useEffect, useRef } from 'react';
import { Article } from '@/types/api';
import { useChatWebSocket } from '@/hooks/useChatWebSocket';
import { MessageBubble } from './MessageBubble';
import { ChatInput } from './ChatInput';
import { TypingIndicator } from './TypingIndicator';
import { ArticleCard } from '@/components/feed/ArticleCard';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { ChatBubbleBottomCenterTextIcon } from '@heroicons/react/24/outline';
import { cn } from '@/lib/utils';

interface ChatInterfaceProps {
  article: Article;
  userId?: string;
  className?: string;
}

export function ChatInterface({ article, userId, className }: ChatInterfaceProps) {
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const { messages, sendMessage, connecting, isResponding } = useChatWebSocket({
    articleId: article.id,
    userId
  });

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, isResponding]);

  const handleSendMessage = (message: string) => {
    sendMessage(message);
  };

  return (
    <div className={cn('flex flex-col lg:flex-row h-full gap-4', className)}>
      {/* Article Card - Compact on mobile, full sidebar on large screens */}
      <div className="shrink-0 lg:w-96 lg:max-w-96 lg:h-full">
        {/* Mobile: Compact version */}
        <div className="block lg:hidden">
          <ArticleCard article={article} showChatButton={false} showShareButton={true} compact={true} />
        </div>
        {/* Desktop: Full version */}
        <div className="hidden lg:block h-full">
          <ArticleCard article={article} showChatButton={false} showShareButton={true} fullHeight={true} />
        </div>
      </div>

      {/* Messages Container */}
      <Card className="flex-1 flex flex-col overflow-hidden min-h-0">
        <CardHeader className="shrink-0 py-2 lg:py-3 border-b">
          <div className="flex items-center gap-2">
            <ChatBubbleBottomCenterTextIcon className="h-5 w-5 text-accent" />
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
              {isResponding && <TypingIndicator />}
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
          placeholder={
            connecting
              ? "Connecting..."
              : "Ask a question about this article..."
          }
          disabled={connecting}
        />
      </Card>
    </div>
  );
}
