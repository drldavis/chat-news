import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle
} from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { CheckCircleIcon, CreditCardIcon, SparklesIcon } from '@heroicons/react/24/outline';
import { useBillingActions } from '@/hooks/useBillingActions';

interface UpgradeModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function UpgradeModal({ open, onOpenChange }: UpgradeModalProps) {
  const { startCheckout, isCheckoutLoading, isBusy } = useBillingActions();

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

        <div className="space-y-4">
          <div className="rounded-lg border bg-muted/40 p-4 sm:p-5 space-y-4">
            <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
              <div className="space-y-1">
                <p className="text-sm text-muted-foreground">Monthly plan</p>
                <h3 className="text-xl font-semibold">ChatNews Paid</h3>
                <p className="text-sm text-muted-foreground">
                  Higher limits, fresher content, and priority access.
                </p>
              </div>
              <Badge variant="secondary">Priority access</Badge>
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              {[
                {
                  title: 'More daily depth',
                  description: 'Higher article and chat limits so you can keep digging.',
                },
                {
                  title: 'Faster refresh',
                  description: 'Priority crawling and summary updates.',
                },
                {
                  title: 'On-demand coverage',
                  description: 'Ask for recrawls when you need them most.',
                },
                {
                  title: 'Pause anytime',
                  description: 'Stripe-managed billing keeps things flexible.',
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
        </div>

        <DialogFooter className="sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <CreditCardIcon className="h-4 w-4" />
            Checkout is handled securely by Stripe.
          </div>
          <div className="flex w-full justify-end gap-2 sm:w-auto">
            <Button
              variant="outline"
              onClick={() => onOpenChange(false)}
              className="flex-1 sm:flex-none"
              disabled={isBusy}
            >
              Not now
            </Button>
            <Button
              onClick={startCheckout}
              disabled={isBusy}
              className="flex-1 sm:flex-none"
            >
              {isCheckoutLoading ? 'Redirecting...' : 'Upgrade with Stripe'}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
