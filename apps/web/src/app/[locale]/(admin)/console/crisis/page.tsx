'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type RiskFlag = components['schemas']['RiskFlag'];

export default function CrisisConsolePage() {
  const t = useTranslations('Safety');
  const [flags, setFlags] = useState<RiskFlag[]>([]);
  const [outcomeByFlag, setOutcomeByFlag] = useState<Record<string, string>>({});

  async function loadFlags() {
    const { data } = await apiClient.GET('/risk-flags');
    if (data) {
      setFlags(data.flags);
    }
  }

  async function handleAck(id: string) {
    await apiClient.POST('/risk-flags/{id}/ack', { params: { path: { id } } });
    await loadFlags();
  }

  async function handleClose(id: string) {
    const outcome = (outcomeByFlag[id] ?? '').trim();
    if (!outcome) return;
    await apiClient.POST('/risk-flags/{id}/close', {
      params: { path: { id } },
      body: { outcome },
    });
    await loadFlags();
  }

  return (
    <main className="mx-auto max-w-5xl space-y-6 px-4 py-10">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold text-[#1c2526]">{t('consoleTitle')}</h1>
          <p className="text-sm text-[#4a5759]">{t('consoleSubtitle')}</p>
        </div>
        <Button type="button" onClick={loadFlags}>
          {t('refreshQueue')}
        </Button>
      </header>

      {flags.length === 0 ? (
        <Card className="border-[#e2ddd4] bg-white p-6 text-sm text-[#4a5759]">{t('emptyQueue')}</Card>
      ) : (
        <div className="space-y-3">
          {flags.map((f) => (
            <Card key={f.id} className="border-[#e2ddd4] bg-white p-5 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="font-mono text-xs text-[#1c2526]">
                  L{f.level} · {f.source} · {f.status}
                </span>
                <span className="text-xs text-[#4a5759]">{f.created_at}</span>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {f.status === 'open' && (
                  <Button size="sm" onClick={() => handleAck(f.id)}>
                    {t('ackAction')}
                  </Button>
                )}
                {f.status !== 'closed' && (
                  <>
                    <input
                      type="text"
                      aria-label={t('outcomePlaceholder')}
                      placeholder={t('outcomePlaceholder')}
                      value={outcomeByFlag[f.id] ?? ''}
                      onChange={(e) => setOutcomeByFlag({ ...outcomeByFlag, [f.id]: e.target.value })}
                      className="rounded border border-[#d6cfc2] bg-[#faf8f5] px-2.5 py-1.5 text-xs text-[#1c2526]"
                    />
                    <Button size="sm" variant="outline" onClick={() => handleClose(f.id)}>
                      {t('closeAction')}
                    </Button>
                  </>
                )}
              </div>
            </Card>
          ))}
        </div>
      )}
    </main>
  );
}
