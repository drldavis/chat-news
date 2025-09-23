import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { CheckIcon } from '@heroicons/react/24/outline';

interface OnboardingModalProps {
  isOpen: boolean;
  onComplete: () => void;
  onClose: () => void;
}

export function OnboardingModal({ isOpen, onComplete, onClose }: OnboardingModalProps) {
  const [selectedTopics, setSelectedTopics] = useState<string[]>([]);
  const queryClient = useQueryClient();

  // Fetch available topics
  const { data: topicsData, isLoading: isLoadingTopics } = useQuery({
    queryKey: ['onboarding', 'topics'],
    queryFn: async () => {
      const response = await apiClient.getOnboardingTopics();
      return response.topics;
    },
    enabled: isOpen,
  });

  // Complete onboarding mutation
  const completeMutation = useMutation({
    mutationFn: async (topics: string[]) => {
      return apiClient.completeOnboarding(topics);
    },
    onSuccess: () => {
      // Invalidate feed queries to refresh with new preferences
      queryClient.invalidateQueries({ queryKey: ['api', 'feed'] });
      onComplete();
    },
  });

  const handleTopicToggle = (topicId: string) => {
    setSelectedTopics(prev =>
      prev.includes(topicId)
        ? prev.filter(id => id !== topicId)
        : [...prev, topicId]
    );
  };

  const handleComplete = () => {
    if (selectedTopics.length > 0) {
      completeMutation.mutate(selectedTopics);
    }
  };

  const isTopicSelected = (topicId: string) => selectedTopics.includes(topicId);

  return (
    <Dialog open={isOpen} onOpenChange={(open) => { if (!open) onClose(); }}>
      <DialogContent className="max-w-2xl max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Personalize Your News Feed</DialogTitle>
          <DialogDescription>
            Select topics that interest you to get personalized article recommendations.
            You can change these preferences later.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-6">
          {isLoadingTopics ? (
            <div className="grid grid-cols-2 md:grid-cols-3 gap-3">
              {Array.from({ length: 9 }).map((_, i) => (
                <div key={i} className="h-20 bg-muted animate-pulse rounded-lg" />
              ))}
            </div>
          ) : (
            <div className="grid grid-cols-2 md:grid-cols-3 gap-3">
              {topicsData?.map((topic) => (
                <button
                  key={topic.id}
                  onClick={() => handleTopicToggle(topic.id)}
                  className={`
                    relative p-4 rounded-lg border-2 transition-all duration-200
                    ${isTopicSelected(topic.id)
                      ? 'border-primary bg-primary/5 shadow-md'
                      : 'border-border hover:border-primary/50 hover:bg-muted/50'
                    }
                  `}
                >
                  {isTopicSelected(topic.id) && (
                    <div className="absolute top-2 right-2">
                      <CheckIcon className="h-5 w-5 text-primary" />
                    </div>
                  )}
                  <div className="text-left">
                    <h3 className="font-medium text-sm mb-1">{topic.name}</h3>
                    <p className="text-xs text-muted-foreground line-clamp-2">
                      {topic.description}
                    </p>
                  </div>
                </button>
              ))}
            </div>
          )}

          {selectedTopics.length > 0 && (
            <div className="space-y-2">
              <p className="text-sm font-medium">Selected topics:</p>
              <div className="flex flex-wrap gap-2">
                {selectedTopics.map((topicId) => {
                  const topic = topicsData?.find(t => t.id === topicId);
                  return topic ? (
                    <Badge key={topicId} variant="secondary">
                      {topic.name}
                    </Badge>
                  ) : null;
                })}
              </div>
            </div>
          )}

          <div className="flex justify-between items-center pt-4 border-t">
            <p className="text-sm text-muted-foreground">
              {selectedTopics.length === 0
                ? 'Select at least one topic to continue'
                : `${selectedTopics.length} topic${selectedTopics.length !== 1 ? 's' : ''} selected`
              }
            </p>
            <Button
              onClick={handleComplete}
              disabled={selectedTopics.length === 0 || completeMutation.isPending}
              className="min-w-24"
            >
              {completeMutation.isPending ? 'Saving...' : 'Get Started'}
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}