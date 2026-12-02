'use client';

import { useEffect, useState } from 'react';
import { Wallet } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';

type LedgerEntry = components['schemas']['CreditLedgerEntry'];

export default function WalletPage() {
  const t = useTranslations('Care');
  const [total, setTotal] = useState(0);
  const [entries, setEntries] = useState<LedgerEntry[]>([]);

  useEffect(() => {
    void (async () => {
      const bal = await apiClient.GET('/credits/balance');
      if (bal.data) setTotal(bal.data.total);
      const led = await apiClient.GET('/credits/ledger');
      if (led.data) setEntries(led.data.entries);
    })();
  }, []);

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('walletTitle')}</h1>

      <Card variant="bezel">
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm text-[#4A5759]">{t('walletBalanceLabel')}</p>
            <p className="mt-1 text-4xl font-semibold tracking-tight text-[#164E47] tabular-nums">
              {total}
            </p>
          </div>
          <span className="inline-flex h-12 w-12 items-center justify-center rounded-2xl bg-[#F1EFEA] text-[#164E47]">
            <Wallet className="h-6 w-6" strokeWidth={1.5} aria-hidden="true" />
          </span>
        </div>
      </Card>

      <Card variant="elevated">
        {entries.length === 0 ? (
          <EmptyState
            icon={<Wallet className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />}
            title={t('walletEmpty')}
            className="border-none bg-transparent py-8"
          />
        ) : (
          <ul className="divide-y divide-[#E2DDD4] text-sm">
            {entries.map((e) => (
              <li key={e.id} className="flex items-center justify-between gap-4 py-3">
                <span className="text-[#1C2526]">
                  {e.reason} · {e.source} ({e.max_tier})
                </span>
                <span
                  className={`font-mono font-semibold tabular-nums ${
                    e.delta > 0 ? 'text-[#164E47]' : 'text-[#4A5759]'
                  }`}
                >
                  {e.delta > 0 ? `+${e.delta}` : e.delta}
                </span>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
