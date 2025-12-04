import { useState } from 'react';
import { apiClient } from '@/lib/api';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle
} from '@/components/ui/dialog';
import { CheckCircleIcon, CreditCardIcon, SparklesIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';

interface UpgradeModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function UpgradeModal({ open, onOpenChange }: UpgradeModalProps) {
  const [isCheckoutLoading, setCheckoutLoading] = useState(false);
  const [isPortalLoading, setPortalLoading] = useState(false);

  const handleCheckout = async () => {
    setCheckoutLoading(true);
    try {
      const { url } = await apiClient.createCheckoutSession('paid');
      if (url) {
        window.location.assign(url);
        return;
      }
      toast.error('Unable to start checkout right now. Please try again.');
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Unexpected error starting checkout.';
      toast.error(message);
    } finally {
      setCheckoutLoading(false);
    }
  };

  const handlePortal = async () => {
    setPortalLoading(true);
    try {
      const { url } = await apiClient.createBillingPortalSession();
      if (url) {
        window.location.assign(url);
        return;
      }
      toast.error('Unable to open billing portal. Please try again.');
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Unexpected error opening billing portal.';
      toast.error(message);
    } finally {
      setPortalLoading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-xl">
            <SparklesIcon className="h-5 w-5 text-primary" />
            Upgrade your account
          </DialogTitle>
          <DialogDescription>
            Unlock higher limits and priority access when you move to the paid plan.
          </DialogDescription>
        </DialogHeader>

        <div className="rounded-lg border bg-muted/40 p-4 sm:p-5">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-lg font-semibold">ChatNews Paid</h3>
                <Badge variant="secondary">Most popular</Badge>
              </div>
              <p className="text-sm text-muted-foreground mt-1">
                Designed for power users who want more headroom each day.
              </p>
            </div>
            <div className="text-right">
              <p className="text-2xl font-bold">Paid plan</p>
              <p className="text-xs text-muted-foreground">Billed monthly via Stripe</p>
            </div>
          </div>

          <div className="mt-4 grid gap-3 sm:grid-cols-2">
            {[
              {
                title: 'More daily depth',
                description: 'Higher article and chat limits so you can keep digging.',
              },
              {
                title: 'Faster refresh',
                description: 'Priority access for recrawling and summaries.',
              },
              {
                title: 'Manage anytime',
                description: 'Cancel or change your plan in the Stripe portal.',
              },
            ].map((item) => (
              <div
                key={item.title}
                className="flex items-start gap-2 rounded-md bg-background/60 p-3 shadow-sm"
              >
                <CheckCircleIcon className="h-5 w-5 text-primary mt-0.5" />
                <div>
                  <p className="font-medium text-sm">{item.title}</p>
                  <p className="text-sm text-muted-foreground">{item.description}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <DialogFooter className="sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <CreditCardIcon className="h-4 w-4" />
            Payments are handled securely by Stripe.
          </div>
          <div className="flex w-full gap-2 sm:w-auto">
            <Button
              variant="outline"
              onClick={handlePortal}
              disabled={isCheckoutLoading || isPortalLoading}
              className="flex-1 sm:flex-none"
            >
              Manage billing
            </Button>
            <Button
              onClick={handleCheckout}
              disabled={isCheckoutLoading || isPortalLoading}
              className="flex-1 sm:flex-none"
            >
              {isCheckoutLoading ? 'Redirecting…' : 'Upgrade with Stripe'}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
