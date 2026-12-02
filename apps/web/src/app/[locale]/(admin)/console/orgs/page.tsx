'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type Utilisation = components['schemas']['OrgUtilisationResponse'];

export default function OrgPortalPage() {
  const t = useTranslations('Orgs');
  const [orgId, setOrgId] = useState('');
  const [report, setReport] = useState<Utilisation | null>(null);

  async function loadReport() {
    if (!orgId.trim()) return;
    const { data } = await apiClient.GET('/orgs/{id}/utilisation', {
      params: { path: { id: orgId.trim() } },
    });
    if (data) setReport(data);
  }

  return (
    <main className="mx-auto max-w-3xl space-y-6 px-4 py-10">
      <h1 className="text-2xl font-semibold text-[#1c2526]">{t('portalTitle')}</h1>
      <div className="flex gap-2">
        <input
          type="text"
          aria-label="Organisation ID"
          placeholder="Organisation UUID"
          value={orgId}
          onChange={(e) => setOrgId(e.target.value)}
          className="flex-1 rounded-lg border border-[#d6cfc2] bg-white px-3 py-2 text-sm text-[#1c2526]"
        />
        <Button onClick={loadReport}>Load</Button>
      </div>
      {report && (
        <Card className="border-[#e2ddd4] bg-white p-6">
          {report.cohort_suppressed ? (
            <p className="text-sm text-[#4a5759]">{t('cohortSuppressed')}</p>
          ) : (
            <div className="text-sm text-[#1c2526]">
              <p>Enrolled: {report.enrolled_count}</p>
              <p>Sessions used: {report.sessions_used}</p>
            </div>
          )}
        </Card>
      )}
    </main>
  );
}
