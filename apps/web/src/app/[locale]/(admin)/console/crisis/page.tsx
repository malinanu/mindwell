'use client';

import { useState } from 'react';
import { ShieldAlert } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Input } from '@/components/ui/input';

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
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
            {t('consoleTitle')}
          </h1>
          <p className="text-sm text-[#4A5759]">{t('consoleSubtitle')}</p>
        </div>
        <Button type="button" onClick={loadFlags} className="rounded-full">
          {t('refreshQueue')}
        </Button>
      </header>

      {flags.length === 0 ? (
        <EmptyState
          icon={<ShieldAlert className="h-6 w-6 text-[#9E2A2B]" strokeWidth={1.5} aria-hidden="true" />}
          title={t('emptyQueue')}
        />
      ) : (
        <div className="space-y-3">
          {flags.map((f) => (
            <Card key={f.id} variant="elevated" className="space-y-3 p-5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <Badge variant={f.level >= 3 ? 'crisis' : 'accent'}>L{f.level}</Badge>
                  <span className="font-mono text-xs text-[#1C2526]">
                    {f.source} · {f.status}
                  </span>
                </div>
                <span className="text-xs text-[#4A5759] tabular-nums">{f.created_at}</span>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {f.status === 'open' && (
                  <Button size="sm" onClick={() => handleAck(f.id)}>
                    {t('ackAction')}
                  </Button>
                )}
                {f.status !== 'closed' && (
                  <>
                    <Input
                      type="text"
                      aria-label={t('outcomePlaceholder')}
                      placeholder={t('outcomePlaceholder')}
                      value={outcomeByFlag[f.id] ?? ''}
                      onChange={(e) => setOutcomeByFlag({ ...outcomeByFlag, [f.id]: e.target.value })}
                      className="min-h-[36px] max-w-xs py-1.5 text-xs"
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
    </div>
  );
}
