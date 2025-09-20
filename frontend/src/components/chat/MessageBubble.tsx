
import { ChatMessage } from '@/types/api';
import { Card } from '@/components/ui/card';
import { Avatar } from '@/components/ui/avatar';
import { MarkdownContent } from '@/components/ui/markdown-content';
import { UserIcon, CpuChipIcon } from '@heroicons/react/24/outline';
import { formatDistanceToNow } from 'date-fns';
import { cn } from '@/lib/utils';

interface MessageBubbleProps {
  message: ChatMessage;
  className?: string;
}

export function MessageBubble({ message, className }: MessageBubbleProps) {
  const isUser = message.role === 'user';
  const timestamp = new Date(message.created_at);
  const timeAgo = formatDistanceToNow(timestamp, { addSuffix: true });

  return (
    <div className={cn(
      'flex gap-1 lg:gap-3 max-w-[80%] items-start',
      isUser ? 'ml-auto flex-row-reverse' : 'mr-auto',
      className
    )}>
      {/* Avatar */}
      <Avatar className={cn(
        'hidden md:flex h-8 w-8 shrink-0 mt-1 items-center justify-center',
        isUser ? 'bg-chat-assistant text-chat-assistant-foreground' : 'bg-primary text-white'
      )}>
        {isUser ? (
          <UserIcon className="h-4 w-4" />
        ) : (
          <CpuChipIcon className="h-4 w-4" />
        )}
      </Avatar>

      {/* Message Content */}
      <div className={cn(
        'flex flex-col',
        isUser ? 'items-end' : 'items-start'
      )}>
        {/* Message Bubble */}
        <Card className={cn(
          'px-2 py-2 lg:px-4 lg:py-3 shadow-sm border-0 text-sm',
          isUser
            ? 'bg-chat-assistant text-chat-assistant-foreground'
            : 'bg-primary text-white'
        )}>
          <MarkdownContent
            content={message.content}
          />
        </Card>

        {/* Timestamp */}
        <span className={cn(
          'text-xs text-muted-foreground mt-1 px-2',
          isUser ? 'text-right' : 'text-left'
        )}>
          {timeAgo}
        </span>
      </div>
    </div>
  );
}