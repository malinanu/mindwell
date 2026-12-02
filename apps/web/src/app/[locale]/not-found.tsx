import { ArrowLeft } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';

export default function LocaleNotFound() {
  const t = useTranslations('NotFound');

  return (
    <main id="main-content" className="mx-auto flex max-w-2xl flex-1 flex-col items-center justify-center px-4 py-24 text-center">
      <p className="text-xs font-semibold uppercase tracking-[0.2em] text-[#B85D3B]">404</p>
      <h1 className="mt-3 text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl">
        {t('title')}
      </h1>
      <p className="mt-3 max-w-md text-base text-[#4A5759]">{t('description')}</p>
      <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
        <Link
          href="/"
          className="inline-flex min-h-[44px] items-center gap-2 rounded-full bg-[#164E47] px-6 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[#103D37]"
        >
          <ArrowLeft className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
          <span>{t('backHome')}</span>
        </Link>
        <Link
          href="/practitioners"
          className="inline-flex min-h-[44px] items-center rounded-full border border-[#D6CFC2] bg-white px-6 py-2.5 text-sm font-medium text-[#1C2526] transition-colors hover:bg-[#F1EFEA]"
        >
          {t('browsePractitioners')}
        </Link>
      </div>
    </main>
  );
}
