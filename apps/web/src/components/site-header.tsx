import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { LanguageSwitcher } from '@/components/language-switcher';

export function SiteHeader() {
  const t = useTranslations('Common');

  return (
    <header className="border-b border-[#e2ddd4] bg-[#faf8f5]">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-4">
        <Link href="/" className="flex items-center gap-2.5 text-[#1c2526]">
          <span
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg bg-[#1d5b54] text-sm font-semibold text-white"
            aria-hidden="true"
          >
            MW
          </span>
          <span className="text-base font-semibold tracking-tight">{t('brand')}</span>
        </Link>

        <nav className="flex flex-wrap items-center gap-5 text-sm text-[#4a5759]" aria-label="Primary">
          <Link href="/" className="hover:text-[#1c2526]">
            {t('nav.home')}
          </Link>
          <Link href="/dashboard" className="hover:text-[#1c2526]">
            {t('nav.client')}
          </Link>
          <Link href="/portal" className="hover:text-[#1c2526]">
            {t('nav.practitioner')}
          </Link>
          <Link href="/console" className="hover:text-[#1c2526]">
            {t('nav.admin')}
          </Link>
          <Link href="/privacy" className="hover:text-[#1c2526]">
            {t('nav.privacy')}
          </Link>
          <Link
            href="/auth/login"
            className="rounded-lg border border-[#1d5b54] px-3 py-1.5 font-medium text-[#1d5b54] hover:bg-[#1d5b54] hover:text-white"
          >
            {t('nav.signIn')}
          </Link>
        </nav>

        <LanguageSwitcher />
      </div>
    </header>
  );
}
