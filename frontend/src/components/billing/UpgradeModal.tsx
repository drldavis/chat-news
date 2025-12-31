import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle
} from '@/components/ui/dialog';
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
            Upgrade for higher limits
          </DialogTitle>
          <DialogDescription>
            The paid plan only increases how much you can chat each day.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          {/* <div className="rounded-lg border bg-card p-4 sm:p-5 space-y-4 shadow-sm"> */}
          <div className="space-y-1">
            <p className="text-sm text-muted-foreground">ChatNews Paid</p>
            <h3 className="text-lg font-semibold text-foreground">Higher daily chat capacity</h3>
            <p className="text-sm text-muted-foreground leading-relaxed">
              Upgrade boosts the number of articles and chat replies you can use each day.
            </p>
          </div>

          <div className="space-y-3">
            <div className="flex items-start gap-2 rounded-md bg-card p-3 border border-border/60">
              <CheckCircleIcon className="h-5 w-5 text-primary mt-0.5" />
              <div>
                <p className="font-medium text-sm text-foreground">More articles per day</p>
                <p className="text-sm text-muted-foreground">
                  Free covers 1 article daily; paid lets you chat through up to 20.
                </p>
              </div>
            </div>
            <div className="flex items-start gap-2 rounded-md bg-card p-3 border border-border/60">
              <CheckCircleIcon className="h-5 w-5 text-primary mt-0.5" />
              <div>
                <p className="font-medium text-sm text-foreground">More chat replies</p>
                <p className="text-sm text-muted-foreground">
                  Free includes about 20 chat messages per day; paid raises that to roughly 100.
                </p>
              </div>
            </div>
          </div>

          <p className="text-xs text-muted-foreground">
            Browsing the feed stays the same on both plans—the upgrade just increases your daily chat limits.
          </p>
          {/* </div> */}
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
