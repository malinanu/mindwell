'use client';

import { useEffect, useState } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Card } from '@/components/ui/card';

type Article = components['schemas']['Article'];

export default function ArticlesPage() {
  const t = useTranslations('Wave56');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const [articles, setArticles] = useState<Article[]>([]);

  useEffect(() => {
    void (async () => {
      const { data } = await apiClient.GET('/articles', { params: { query: { locale } } });
      if (data) setArticles(data.articles);
    })();
  }, [locale]);

  return (
    <main className="mx-auto max-w-4xl space-y-6 px-4 py-10">
      <h1 className="text-3xl font-semibold text-[#1c2526]">{t('articlesTitle')}</h1>
      <div className="grid gap-4 md:grid-cols-2">
        {articles.map((a) => (
          <Card key={a.id} className="border-[#e2ddd4] bg-white p-5 space-y-2">
            <h2 className="text-lg font-semibold text-[#1c2526]">{a.title}</h2>
            <p className="text-sm text-[#4a5759]">{a.body_md}</p>
          </Card>
        ))}
      </div>
    </main>
  );
}
