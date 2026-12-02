'use client';

import { useState } from 'react';
import { UserCheck } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';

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
    <div className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
          {t('verifyQueueTitle')}
        </h1>
        <Button type="button" onClick={loadQueue} className="rounded-full">
          {t('loadQueueAction')}
        </Button>
      </header>

      {items.length === 0 ? (
        <EmptyState
          icon={<UserCheck className="h-6 w-6" strokeWidth={1.5} aria-hidden="true" />}
          title={t('emptyVerifyQueue')}
        />
      ) : (
        <div className="space-y-3">
          {items.map((p) => (
            <Card
              key={p.id}
              variant="elevated"
              className="flex flex-wrap items-center justify-between gap-4 p-5"
            >
              <div className="space-y-1">
                <div className="flex items-center gap-2">
                  <h2 className="font-semibold text-[#1C2526]">{p.display_name}</h2>
                  <Badge variant={p.is_clinical ? 'clinical' : 'nonClinical'}>
                    {p.is_clinical ? t('clinicalBadge') : t('nonClinicalBadge')}
                  </Badge>
                </div>
                <p className="text-xs text-[#4A5759]">
                  {p.category} · {p.tier}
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
      )}
    </div>
  );
}
