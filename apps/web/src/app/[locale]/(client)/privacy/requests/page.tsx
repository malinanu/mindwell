'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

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
    <main className="mx-auto max-w-3xl space-y-6 px-4 py-10">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('privacyExportTitle')}</h1>
        <Button onClick={requestAccessExport}>{t('requestExport')}</Button>
      </div>
      <Card className="border-[#e2ddd4] bg-white p-5">
        <ul className="divide-y divide-[#e2ddd4] text-sm">
          {requests.map((r) => (
            <li key={r.id} className="flex justify-between py-2">
              <span>
                {r.kind} · {r.status}
              </span>
              <span className="font-mono text-xs text-[#4a5759]">{r.created_at}</span>
            </li>
          ))}
        </ul>
      </Card>
    </main>
  );
}
