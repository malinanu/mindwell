'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Card } from '@/components/ui/card';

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
    <main className="mx-auto max-w-3xl space-y-6 px-4 py-10">
      <h1 className="text-2xl font-semibold text-[#1c2526]">{t('walletTitle')}</h1>
      <Card className="border-[#e2ddd4] bg-white p-6">
        <p className="text-sm text-[#4a5759]">{t('walletBalanceLabel')}</p>
        <p className="mt-1 text-3xl font-semibold text-[#1d5b54]">{total}</p>
      </Card>
      <Card className="border-[#e2ddd4] bg-white p-6">
        <ul className="divide-y divide-[#e2ddd4] text-sm">
          {entries.map((e) => (
            <li key={e.id} className="flex items-center justify-between py-2.5">
              <span>
                {e.reason} · {e.source} ({e.max_tier})
              </span>
              <span className="font-mono font-semibold">{e.delta > 0 ? `+${e.delta}` : e.delta}</span>
            </li>
          ))}
        </ul>
      </Card>
    </main>
  );
}
