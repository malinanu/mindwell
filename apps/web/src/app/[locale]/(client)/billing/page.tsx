'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type Plan = components['schemas']['Plan'];
type Invoice = components['schemas']['Invoice'];

export default function BillingPage() {
  const t = useTranslations('Wave56');
  const [plans, setPlans] = useState<Plan[]>([]);
  const [invoices, setInvoices] = useState<Invoice[]>([]);

  useEffect(() => {
    void (async () => {
      const p = await apiClient.GET('/plans');
      if (p.data) setPlans(p.data.plans);
      const inv = await apiClient.GET('/invoices');
      if (inv.data) setInvoices(inv.data.invoices);
    })();
  }, []);

  async function handleCheckout(planId: string) {
    await apiClient.POST('/checkout', { body: { plan_id: planId } });
  }

  return (
    <main className="mx-auto max-w-4xl space-y-6 px-4 py-10">
      <h1 className="text-2xl font-semibold text-[#1c2526]">{t('billingTitle')}</h1>
      <div className="grid gap-4 md:grid-cols-2">
        {plans.map((p) => (
          <Card key={p.id} className="border-[#e2ddd4] bg-white p-5 space-y-3">
            <h2 className="font-semibold text-[#1c2526]">
              {p.kind} · {p.tier} ({p.credits})
            </h2>
            <p className="text-lg font-semibold text-[#1d5b54]">
              {p.currency} {(p.price_cents / 100).toLocaleString()}
            </p>
            <Button onClick={() => handleCheckout(p.id)}>{t('billingCheckout')}</Button>
          </Card>
        ))}
      </div>

      <section className="space-y-3">
        <h2 className="text-lg font-semibold text-[#1c2526]">{t('invoicesTitle')}</h2>
        <Card className="border-[#e2ddd4] bg-white p-5">
          <ul className="divide-y divide-[#e2ddd4] text-sm">
            {invoices.map((i) => (
              <li key={i.order_id} className="flex justify-between py-2">
                <span>
                  {i.order_id} · {i.description}
                </span>
                <span>
                  {i.currency} {(i.amount_cents / 100).toFixed(2)} ({i.status})
                </span>
              </li>
            ))}
          </ul>
        </Card>
      </section>
    </main>
  );
}
