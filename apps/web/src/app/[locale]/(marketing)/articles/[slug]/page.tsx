import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { ArrowLeft } from 'lucide-react';
import { getTranslations } from 'next-intl/server';
import { Link } from '@/i18n/routing';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { MarkdownContent } from '@/components/markdown-content';

type Article = components['schemas']['Article'];

const API_BASE =
  process.env.INTERNAL_API_URL?.replace(/\/$/, '') ??
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, '') ??
  'http://localhost:8080/v1';

async function fetchArticle(slug: string, locale: string): Promise<Article | null> {
  try {
    const res = await fetch(
      `${API_BASE}/articles/${encodeURIComponent(slug)}?locale=${encodeURIComponent(locale)}`,
      { next: { revalidate: 60 } },
    );
    if (!res.ok) return null;
    return (await res.json()) as Article;
  } catch {
    return null;
  }
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}): Promise<Metadata> {
  const { locale, slug } = await params;
  const article = await fetchArticle(slug, locale);
  if (!article) {
    return {
      title: 'Article | MindWell Sri Lanka',
    };
  }
  const description = article.body_md.replace(/[#*_`>\[\]()-]/g, ' ').replace(/\s+/g, ' ').trim().slice(0, 155);
  return {
    title: `${article.title} | MindWell Sri Lanka`,
    description,
    openGraph: {
      title: article.title,
      description,
      type: 'article',
      locale,
      publishedTime: article.published_at ?? undefined,
    },
    alternates: {
      languages: {
        en: `/en/articles/${slug}`,
        si: `/si/articles/${slug}`,
        ta: `/ta/articles/${slug}`,
      },
    },
  };
}

export default async function ArticleDetailPage({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}) {
  const { locale, slug } = await params;
  const article = await fetchArticle(slug, locale);
  if (!article) {
    notFound();
  }
  const t = await getTranslations({ locale, namespace: 'Wave56' });

  return (
    <article className="mx-auto max-w-3xl space-y-8 px-4 py-12 sm:px-6">
      <div>
        <Link
          href="/articles"
          className="inline-flex items-center gap-2 text-sm font-medium text-[#164E47] hover:underline"
        >
          <ArrowLeft className="h-4 w-4" aria-hidden="true" />
          {t('articlesBackToList')}
        </Link>
      </div>

      <header className="space-y-4 border-b border-[#E2DDD4] pb-6">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="neutral">{article.locale.toUpperCase()}</Badge>
          {article.tags.map((tag) => (
            <Badge key={tag} variant="neutral">
              {tag}
            </Badge>
          ))}
        </div>
        <h1 className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl">
          {article.title}
        </h1>
        {article.published_at && (
          <p className="text-xs text-[#4A5759]">
            {new Date(article.published_at).toLocaleDateString(locale, {
              year: 'numeric',
              month: 'long',
              day: 'numeric',
            })}
          </p>
        )}
      </header>

      <div className="max-w-[65ch]">
        <MarkdownContent content={article.body_md} />
      </div>
    </article>
  );
}
