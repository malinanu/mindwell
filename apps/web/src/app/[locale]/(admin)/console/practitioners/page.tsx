'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type PractitionerProfile = components['schemas']['PractitionerProfile'];

export default function AdminPractitionersPage() {
  const t = useTranslations('Practitioners');
  const [items, setItems] = useState<PractitionerProfile[]>([]);

  async function loadQueue() {
    const { data } = await apiClient.GET('/admin/practitioners', {
      params: { query: { status: 'pending_review' } },
    });
    if (data) {
      setItems(data.practitioners);
    }
  }

  async function handleApprove(p: PractitionerProfile) {
    await apiClient.POST('/admin/practitioners/{id}/approve', {
      params: { path: { id: p.id } },
      body: { tier: p.tier, review_score: 85, background_clear: true, notes: 'Approved in verification queue' },
    });
    await loadQueue();
  }

  async function handleReject(id: string) {
    await apiClient.POST('/admin/practitioners/{id}/reject', {
      params: { path: { id } },
      body: { reason: 'Incomplete credentials' },
    });
    await loadQueue();
  }

  return (
    <main className="mx-auto max-w-5xl space-y-6 px-4 py-10">
      <header className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('verifyQueueTitle')}</h1>
        <Button type="button" onClick={loadQueue}>
          {t('filterAll')}
        </Button>
      </header>

      <div className="space-y-3">
        {items.map((p) => (
          <Card key={p.id} className="flex flex-wrap items-center justify-between gap-4 border-[#e2ddd4] bg-white p-5">
            <div>
              <h2 className="font-semibold text-[#1c2526]">{p.display_name}</h2>
              <p className="text-xs text-[#4a5759]">
                {p.category} · {p.tier} · {p.is_clinical ? t('clinicalBadge') : t('nonClinicalBadge')}
              </p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" onClick={() => handleApprove(p)}>
                {t('approveAction')}
              </Button>
              <Button size="sm" variant="outline" onClick={() => handleReject(p.id)}>
                {t('rejectAction')}
              </Button>
            </div>
          </Card>
        ))}
      </div>
    </main>
  );
}
