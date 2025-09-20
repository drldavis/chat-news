import { cn } from '@/lib/utils';
import type { FeedTab } from '@/types/feed';

interface FeedTabsProps {
  activeTab: FeedTab;
  onTabChange: (tab: FeedTab) => void;
  className?: string;
}

export function FeedTabs({ activeTab, onTabChange, className }: FeedTabsProps) {
  return (
    <div className={cn('flex w-full border-b border-border', className)}>
      <button
        onClick={() => onTabChange('for-you')}
        className={cn(
          'flex-1 px-4 py-3 text-sm font-medium transition-colors relative',
          'hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-inset',
          activeTab === 'for-you'
            ? 'text-foreground border-b-2 border-primary'
            : 'text-muted-foreground hover:text-foreground'
        )}
      >
        For You
        {activeTab === 'for-you' && (
          <div className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary" />
        )}
      </button>

      <button
        onClick={() => onTabChange('top-stories')}
        className={cn(
          'flex-1 px-4 py-3 text-sm font-medium transition-colors relative',
          'hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-inset',
          activeTab === 'top-stories'
            ? 'text-foreground border-b-2 border-primary'
            : 'text-muted-foreground hover:text-foreground'
        )}
      >
        Top Stories
        {activeTab === 'top-stories' && (
          <div className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary" />
        )}
      </button>
    </div>
  );
}