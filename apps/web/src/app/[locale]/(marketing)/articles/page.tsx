'use client';

import { useEffect, useState } from 'react';
import { BookOpen } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Skeleton } from '@/components/ui/skeleton';

type Article = components['schemas']['Article'];

export default function ArticlesPage() {
  const t = useTranslations('Wave56');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const [articles, setArticles] = useState<Article[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    void (async () => {
      setLoading(true);
      try {
        const { data } = await apiClient.GET('/articles', { params: { query: { locale } } });
        if (data) {
          setArticles(data.articles);
        } else {
          setArticles([]);
        }
      } catch {
        setArticles([]);
      } finally {
        setLoading(false);
      }
    })();
  }, [locale]);

  return (
    <div className="mx-auto max-w-4xl space-y-8 px-4 py-12 sm:px-6">
      <header className="max-w-[65ch] space-y-2 border-b border-[#E2DDD4] pb-6">
        <h1 className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl">
          {t('articlesTitle')}
        </h1>
        <p className="text-base text-[#4A5759]">{t('articlesSubtitle')}</p>
      </header>

      {loading ? (
        <div className="grid gap-5 md:grid-cols-2">
          <Skeleton className="h-44 w-full" />
          <Skeleton className="h-44 w-full" />
        </div>
      ) : articles.length === 0 ? (
        <EmptyState
          icon={<BookOpen className="h-6 w-6" strokeWidth={1.5} aria-hidden="true" />}
          title={t('articlesEmpty')}
        />
      ) : (
        <div className="grid gap-6 md:grid-cols-2">
          {articles.map((a) => (
            <Link key={a.id} href={`/articles/${a.slug}`} className="group block focus:outline-none">
              <Card
                variant="elevated"
                className="h-full space-y-3 transition-all duration-200 group-hover:border-[#164E47]/50 group-focus-visible:ring-2 group-focus-visible:ring-[#164E47]"
              >
                <div className="flex flex-wrap gap-1.5">
                  {a.tags.map((tag) => (
                    <Badge key={tag} variant="neutral">
                      {tag}
                    </Badge>
                  ))}
                </div>
                <h2 className="text-xl font-semibold tracking-tight text-[#1C2526] group-hover:text-[#164E47]">
                  {a.title}
                </h2>
                <p className="line-clamp-3 max-w-[65ch] text-sm leading-relaxed text-[#4A5759]">
                  {a.body_md}
                </p>
                <p className="text-xs font-medium text-[#164E47]">{t('articlesReadMore')}</p>
              </Card>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
