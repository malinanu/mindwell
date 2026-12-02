'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function EnrollPage() {
  const t = useTranslations('Orgs');
  const [code, setCode] = useState('');
  const [done, setDone] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setDone(false);
    const { data } = await apiClient.POST('/enroll', { body: { code: code.trim() } });
    if (data) setDone(true);
  }

  return (
    <main className="mx-auto max-w-md px-4 py-10">
      <Card className="border-[#e2ddd4] bg-white p-6 space-y-4">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('enrollTitle')}</h1>
        <p className="text-sm text-[#4a5759]">{t('enrollSubtitle')}</p>
        <form onSubmit={handleSubmit} className="space-y-4">
          <input
            type="text"
            aria-label={t('codeLabel')}
            placeholder={t('codeLabel')}
            required
            value={code}
            onChange={(e) => setCode(e.target.value)}
            className="w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
          />
          {done && <p className="text-sm font-medium text-[#1d5b54]">{t('enrolledSuccess')}</p>}
          <Button type="submit" className="w-full">
            {t('enrollSubmit')}
          </Button>
        </form>
      </Card>
    </main>
  );
}
