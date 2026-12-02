'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type PractitionerProfile = components['schemas']['PractitionerProfile'];

export default function PractitionersDirectoryPage() {
  const t = useTranslations('Practitioners');
  const [query, setQuery] = useState('');
  const [clinicalFilter, setClinicalFilter] = useState<'all' | 'clinical' | 'non_clinical'>('all');
  const [items, setItems] = useState<PractitionerProfile[]>([]);

  async function loadDirectory(q: string, filter: 'all' | 'clinical' | 'non_clinical') {
    const { data } = await apiClient.GET('/practitioners', {
      params: {
        query: {
          q: q || undefined,
          clinical: filter === 'all' ? undefined : filter === 'clinical',
        },
      },
    });
    if (data) {
      setItems(data.practitioners);
    }
  }

  useEffect(() => {
    void loadDirectory('', 'all');
  }, []);

  function handleSearch(e: FormEvent) {
    e.preventDefault();
    void loadDirectory(query, clinicalFilter);
  }

  return (
    <main className="mx-auto max-w-5xl space-y-6 px-4 py-10">
      <header className="space-y-1">
        <h1 className="text-3xl font-semibold text-[#1c2526]">{t('directoryTitle')}</h1>
        <p className="text-sm text-[#4a5759]">{t('directorySubtitle')}</p>
      </header>

      <form onSubmit={handleSearch} className="flex flex-wrap gap-3">
        <input
          type="text"
          aria-label={t('searchPlaceholder')}
          placeholder={t('searchPlaceholder')}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          className="flex-1 rounded-lg border border-[#d6cfc2] bg-white px-3 py-2 text-sm text-[#1c2526]"
        />
        <select
          aria-label={t('filterAll')}
          value={clinicalFilter}
          onChange={(e) => {
            const v = e.target.value as 'all' | 'clinical' | 'non_clinical';
            setClinicalFilter(v);
            void loadDirectory(query, v);
          }}
          className="rounded-lg border border-[#d6cfc2] bg-white px-3 py-2 text-sm text-[#1c2526]"
        >
          <option value="all">{t('filterAll')}</option>
          <option value="clinical">{t('filterClinical')}</option>
          <option value="non_clinical">{t('filterNonClinical')}</option>
        </select>
        <Button type="submit">{t('filterAll')}</Button>
      </form>

      {items.length === 0 ? (
        <Card className="border-[#e2ddd4] bg-white p-6 text-sm text-[#4a5759]">{t('emptyDirectory')}</Card>
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {items.map((p) => (
            <Card key={p.id} className="border-[#e2ddd4] bg-white p-5 space-y-2">
              <div className="flex items-center justify-between gap-2">
                <h2 className="text-lg font-semibold text-[#1c2526]">{p.display_name}</h2>
                <span
                  className={
                    p.is_clinical
                      ? 'rounded-full bg-[#1d5b54] px-2.5 py-0.5 text-xs font-medium text-white'
                      : 'rounded-full bg-[#e2ddd4] px-2.5 py-0.5 text-xs font-medium text-[#1c2526]'
                  }
                >
                  {p.is_clinical ? t('clinicalBadge') : t('nonClinicalBadge')}
                </span>
              </div>
              <p className="text-xs uppercase tracking-wide text-[#4a5759]">
                {p.category} · {p.tier}
              </p>
              <p className="text-sm text-[#4a5759]">{p.bio_by_locale?.en ?? ''}</p>
            </Card>
          ))}
        </div>
      )}
    </main>
  );
}
