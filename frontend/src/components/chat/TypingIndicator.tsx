import { Card } from '@/components/ui/card';
import { Avatar } from '@/components/ui/avatar';
import { CpuChipIcon } from '@heroicons/react/24/outline';
import { cn } from '@/lib/utils';

interface TypingIndicatorProps {
  className?: string;
}

export function TypingIndicator({ className }: TypingIndicatorProps) {
  return (
    <div className={cn('flex gap-1 lg:gap-3 max-w-[80%] items-start mr-auto', className)}>
      <Avatar className="hidden md:flex h-8 w-8 shrink-0 mt-1 items-center justify-center bg-primary text-white">
        <CpuChipIcon className="h-4 w-4" />
      </Avatar>

      <div className="flex flex-col items-start">
        <Card className="px-2 py-2 lg:px-4 lg:py-3 shadow-sm border-0 text-sm bg-primary text-white">
          <div className="flex items-center gap-1">
            <span className="h-2 w-2 rounded-full bg-white/90 animate-bounce" />
            <span className="h-2 w-2 rounded-full bg-white/70 animate-bounce [animation-delay:0.15s]" />
            <span className="h-2 w-2 rounded-full bg-white/50 animate-bounce [animation-delay:0.3s]" />
          </div>
        </Card>
      </div>
    </div>
  );
}
