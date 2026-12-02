'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type Suggestion = components['schemas']['MatchSuggestion'];

export default function MatchingPage() {
  const t = useTranslations('Care');
  const [suggestions, setSuggestions] = useState<Suggestion[]>([]);

  useEffect(() => {
    void (async () => {
      const { data } = await apiClient.GET('/matching/suggestions');
      if (data) setSuggestions(data.suggestions);
    })();
  }, []);

  async function choosePractitioner(practitionerId: string) {
    await apiClient.POST('/matching/choose', { body: { practitioner_id: practitionerId } });
  }

  return (
    <main className="mx-auto max-w-4xl space-y-6 px-4 py-10">
      <h1 className="text-2xl font-semibold text-[#1c2526]">{t('matchingTitle')}</h1>
      <div className="grid gap-4 md:grid-cols-3">
        {suggestions.map((s) => (
          <Card key={s.practitioner.id} className="border-[#e2ddd4] bg-white p-5 space-y-3">
            <h2 className="font-semibold text-[#1c2526]">{s.practitioner.display_name}</h2>
            <p className="text-xs text-[#4a5759]">
              {s.practitioner.category} · {s.practitioner.tier}
            </p>
            <Button className="w-full" onClick={() => choosePractitioner(s.practitioner.id)}>
              {t('matchingChoose')}
            </Button>
          </Card>
        ))}
      </div>
    </main>
  );
}
