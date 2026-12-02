'use client';

import { useEffect, useState } from 'react';
import { CheckCircle2, Receipt } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';

type Plan = components['schemas']['Plan'];
type Invoice = components['schemas']['Invoice'];

export default function BillingPage() {
  const t = useTranslations('Wave56');
  const [plans, setPlans] = useState<Plan[]>([]);
  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [checkoutStarted, setCheckoutStarted] = useState(false);

  useEffect(() => {
    void (async () => {
      const p = await apiClient.GET('/plans');
      if (p.data) setPlans(p.data.plans);
      const inv = await apiClient.GET('/invoices');
      if (inv.data) setInvoices(inv.data.invoices);
    })();
  }, []);

  async function handleCheckout(planId: string) {
    setCheckoutStarted(false);
    await apiClient.POST('/checkout', { body: { plan_id: planId } });
    setCheckoutStarted(true);
  }

  return (
    <div className="mx-auto max-w-4xl space-y-8">
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('billingTitle')}</h1>

      {checkoutStarted && (
        <p
          role="status"
          className="flex items-center gap-2 rounded-xl border border-[#164E47]/20 bg-[#164E47]/8 px-4 py-3 text-sm font-medium text-[#164E47]"
        >
          <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
          <span>{t('billingCheckoutStarted')}</span>
        </p>
      )}

      {plans.length > 0 && (
        <div className="grid gap-5 md:grid-cols-2">
          {plans.map((p) => (
            <Card key={p.id} variant="elevated" className="flex flex-col justify-between space-y-4">
              <div className="space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="text-lg font-semibold text-[#1C2526]">
                    {p.kind} · {p.tier}
                  </h2>
                  <Badge variant="neutral" className="tabular-nums">
                    {p.credits}
                  </Badge>
                </div>
                <p className="text-2xl font-semibold text-[#164E47] tabular-nums">
                  {p.currency} {(p.price_cents / 100).toLocaleString()}
                </p>
              </div>
              <Button className="w-full rounded-full" onClick={() => handleCheckout(p.id)}>
                {t('billingCheckout')}
              </Button>
            </Card>
          ))}
        </div>
      )}

      <section className="space-y-3">
        <h2 className="text-lg font-semibold text-[#1C2526]">{t('invoicesTitle')}</h2>
        <Card variant="elevated">
          {invoices.length === 0 ? (
            <EmptyState
              icon={<Receipt className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />}
              title={t('invoicesEmpty')}
              className="border-none bg-transparent py-8"
            />
          ) : (
            <ul className="divide-y divide-[#E2DDD4] text-sm">
              {invoices.map((i) => (
                <li key={i.order_id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                  <span className="text-[#1C2526]">
                    <span className="font-mono text-xs text-[#4A5759]">{i.order_id}</span> ·{' '}
                    {i.description}
                  </span>
                  <span className="font-mono font-medium text-[#1C2526] tabular-nums">
                    {i.currency} {(i.amount_cents / 100).toFixed(2)} ({i.status})
                  </span>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </section>
    </div>
  );
}
