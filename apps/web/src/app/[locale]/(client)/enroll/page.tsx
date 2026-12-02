'use client';

import { useState, type FormEvent } from 'react';
import { CheckCircle2 } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';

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
    <div className="mx-auto max-w-md">
      <Card variant="bezel">
        <div className="space-y-5">
          <div className="space-y-1.5">
            <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
              {t('enrollTitle')}
            </h1>
            <p className="text-sm text-[#4A5759]">{t('enrollSubtitle')}</p>
          </div>
          <form onSubmit={handleSubmit} className="space-y-4">
            <Input
              type="text"
              aria-label={t('codeLabel')}
              placeholder={t('codeLabel')}
              required
              value={code}
              onChange={(e) => setCode(e.target.value)}
            />
            {done && (
              <p role="status" className="flex items-center gap-2 text-sm font-medium text-[#164E47]">
                <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
                <span>{t('enrolledSuccess')}</span>
              </p>
            )}
            <Button type="submit" className="w-full rounded-full">
              {t('enrollSubmit')}
            </Button>
          </form>
        </div>
      </Card>
    </div>
  );
}
