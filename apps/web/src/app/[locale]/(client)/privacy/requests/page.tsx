'use client';

import { useEffect, useState } from 'react';
import { Shield } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';

type DataRequest = components['schemas']['DataRequest'];

export default function PrivacyRequestsPage() {
  const t = useTranslations('Wave56');
  const [requests, setRequests] = useState<DataRequest[]>([]);

  async function loadRequests() {
    const { data } = await apiClient.GET('/privacy/requests');
    if (data) setRequests(data.requests);
  }

  useEffect(() => {
    void loadRequests();
  }, []);

  async function requestAccessExport() {
    await apiClient.POST('/privacy/requests', { body: { kind: 'access' } });
    await loadRequests();
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
          {t('privacyExportTitle')}
        </h1>
        <Button onClick={requestAccessExport} className="rounded-full">
          {t('requestExport')}
        </Button>
      </div>

      <Card variant="elevated">
        {requests.length === 0 ? (
          <EmptyState
            icon={<Shield className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />}
            title={t('privacyRequestsEmpty')}
            className="border-none bg-transparent py-8"
          />
        ) : (
          <ul className="divide-y divide-[#E2DDD4] text-sm">
            {requests.map((r) => (
              <li key={r.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-[#1C2526]">{r.kind}</span>
                  <Badge variant="neutral">{r.status}</Badge>
                </div>
                <span className="font-mono text-xs text-[#4A5759] tabular-nums">
                  {r.created_at}
                </span>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
