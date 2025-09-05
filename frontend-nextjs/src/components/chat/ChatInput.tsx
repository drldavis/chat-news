'use client';

import { useState, useRef, KeyboardEvent } from 'react';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { PaperAirplaneIcon } from '@heroicons/react/24/outline';
import { cn } from '@/lib/utils';

interface ChatInputProps {
  onSendMessage: (message: string) => void;
  disabled?: boolean;
  placeholder?: string;
  className?: string;
}

export function ChatInput({ 
  onSendMessage, 
  disabled = false, 
  placeholder = "Ask a question about this article...",
  className 
}: ChatInputProps) {
  const [message, setMessage] = useState('');
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const handleSend = () => {
    const trimmedMessage = message.trim();
    if (trimmedMessage && !disabled) {
      onSendMessage(trimmedMessage);
      setMessage('');
      // Reset textarea height
      if (textareaRef.current) {
        textareaRef.current.style.height = 'auto';
      }
    }
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  const handleInputChange = (value: string) => {
    setMessage(value);
    
    // Auto-resize textarea
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto';
      textareaRef.current.style.height = `${textareaRef.current.scrollHeight}px`;
    }
  };

  return (
    <div className={cn(
      'flex items-end gap-2 p-4 border-t bg-background/80 backdrop-blur-sm',
      className
    )}>
      <div className="flex-1">
        <Textarea
          ref={textareaRef}
          value={message}
          onChange={(e) => handleInputChange(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={placeholder}
          disabled={disabled}
          className={cn(
            'min-h-[44px] max-h-32 resize-none border-2',
            'focus:border-primary transition-colors',
            disabled && 'opacity-50 cursor-not-allowed'
          )}
          rows={1}
        />
        <div className="flex items-center justify-between mt-2 text-xs text-muted-foreground">
          <span>Press Enter to send, Shift+Enter for new line</span>
          <span>{message.length}/1000</span>
        </div>
      </div>
      
      <Button
        onClick={handleSend}
        disabled={disabled || !message.trim() || message.length > 1000}
        size="default"
        className={cn(
          'shrink-0 h-11 w-11 p-0',
          'transition-all duration-200',
          !disabled && message.trim() && message.length <= 1000
            ? 'bg-primary hover:bg-primary/90 text-primary-foreground'
            : 'bg-muted hover:bg-muted/80 text-muted-foreground'
        )}
        aria-label="Send message"
      >
        <PaperAirplaneIcon className="h-5 w-5" />
      </Button>
    </div>
  );
}