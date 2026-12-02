'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { Search, UserCheck } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';

type PractitionerProfile = components['schemas']['PractitionerProfile'];

export default function PractitionersDirectoryPage() {
  const t = useTranslations('Practitioners');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const [query, setQuery] = useState('');
  const [clinicalFilter, setClinicalFilter] = useState<'all' | 'clinical' | 'non_clinical'>('all');
  const [items, setItems] = useState<PractitionerProfile[]>([]);
  const [loading, setLoading] = useState(true);

  async function loadDirectory(q: string, filter: 'all' | 'clinical' | 'non_clinical') {
    setLoading(true);
    try {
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
      } else {
        setItems([]);
      }
    } catch {
      setItems([]);
    } finally {
      setLoading(false);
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
    <div className="mx-auto max-w-6xl space-y-8 px-4 py-12 sm:px-6">
      <header className="max-w-[65ch] space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl">
          {t('directoryTitle')}
        </h1>
        <p className="text-base text-[#4A5759]">{t('directorySubtitle')}</p>
      </header>

      <Card variant="surface" className="p-4 sm:p-5">
        <form onSubmit={handleSearch} className="flex flex-col gap-3 sm:flex-row">
          <div className="relative flex-1">
            <Search
              className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#4A5759]"
              strokeWidth={1.5}
              aria-hidden="true"
            />
            <Input
              type="text"
              aria-label={t('searchPlaceholder')}
              placeholder={t('searchPlaceholder')}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              className="bg-white pl-10"
            />
          </div>
          <Select
            aria-label={t('filterAll')}
            value={clinicalFilter}
            onChange={(e) => {
              const v = e.target.value as 'all' | 'clinical' | 'non_clinical';
              setClinicalFilter(v);
              void loadDirectory(query, v);
            }}
            className="bg-white sm:w-52"
          >
            <option value="all">{t('filterAll')}</option>
            <option value="clinical">{t('filterClinical')}</option>
            <option value="non_clinical">{t('filterNonClinical')}</option>
          </Select>
          <Button type="submit" className="sm:w-auto">
            {t('searchAction')}
          </Button>
        </form>
      </Card>

      {loading ? (
        <div className="grid gap-5 md:grid-cols-2">
          <Skeleton className="h-44 w-full" />
          <Skeleton className="h-44 w-full" />
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          icon={<UserCheck className="h-6 w-6" strokeWidth={1.5} aria-hidden="true" />}
          title={t('emptyDirectory')}
        />
      ) : (
        <div className="grid gap-5 md:grid-cols-2">
          {items.map((p) => {
            const localizedBio = p.bio_by_locale?.[locale] ?? p.bio_by_locale?.en ?? '';
            return (
              <Card key={p.id} variant="elevated" className="flex flex-col justify-between space-y-4">
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-3">
                    <div>
                      <h2 className="text-lg font-semibold text-[#1C2526]">{p.display_name}</h2>
                      <p className="mt-0.5 text-xs uppercase tracking-wider text-[#4A5759]">
                        {p.category.replace(/_/g, ' ')} · {p.tier}
                      </p>
                    </div>
                    <Badge variant={p.is_clinical ? 'clinical' : 'nonClinical'}>
                      {p.is_clinical ? t('clinicalBadge') : t('nonClinicalBadge')}
                    </Badge>
                  </div>
                  {localizedBio && (
                    <p className="text-sm leading-relaxed text-[#4A5759]">{localizedBio}</p>
                  )}
                </div>

                {(p.languages?.length > 0 || p.modalities?.length > 0) && (
                  <div className="flex flex-wrap gap-1.5 border-t border-[#E2DDD4] pt-3">
                    {p.languages?.map((lang) => (
                      <Badge key={lang} variant="neutral">
                        {lang.toUpperCase()}
                      </Badge>
                    ))}
                    {p.modalities?.map((mod) => (
                      <Badge key={mod} variant="accent">
                        {mod.replace(/_/g, ' ')}
                      </Badge>
                    ))}
                  </div>
                )}
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
