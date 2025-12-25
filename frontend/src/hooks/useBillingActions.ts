import { useCallback, useState } from 'react';
import { apiClient } from '@/lib/api';
import { toast } from 'sonner';

export function useBillingActions() {
  const [isCheckoutLoading, setCheckoutLoading] = useState(false);
  const [isPortalLoading, setPortalLoading] = useState(false);

  const startCheckout = useCallback(async () => {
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
  }, []);

  const openBillingPortal = useCallback(async () => {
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
  }, []);

  return {
    startCheckout,
    openBillingPortal,
    isCheckoutLoading,
    isPortalLoading,
    isBusy: isCheckoutLoading || isPortalLoading,
  };
}
