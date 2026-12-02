'use client';

import { useLocale, useTranslations } from 'next-intl';
import { usePathname, useRouter, type Locale } from '@/i18n/routing';

const localeLabels: Record<Locale, string> = {
  en: 'English',
  si: 'සිංහල',
  ta: 'தமிழ்',
};

export function LanguageSwitcher() {
  const t = useTranslations('Common');
  const locale = useLocale() as Locale;
  const pathname = usePathname();
  const router = useRouter();

  const onChange = (nextLocale: Locale) => {
    router.replace(pathname, { locale: nextLocale });
  };

  return (
    <div
      className="inline-flex items-center gap-0.5 rounded-full border border-[#E2DDD4] bg-[#F1EFEA] p-1"
      role="group"
      aria-label={t('languageLabel')}
    >
      {(['en', 'si', 'ta'] as const).map((code) => {
        const active = locale === code;
        return (
          <button
            key={code}
            type="button"
            onClick={() => onChange(code)}
            aria-pressed={active}
            className={`min-h-[34px] whitespace-nowrap rounded-full px-2 text-[11px] font-medium transition-all duration-200 cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] 2xl:px-2.5 2xl:text-xs ${
              active
                ? 'bg-white text-[#1C2526] shadow-[0_1px_4px_rgba(22,78,71,0.12)]'
                : 'text-[#4A5759] hover:text-[#1C2526]'
            }`}
          >
            {localeLabels[code]}
          </button>
        );
      })}
    </div>
  );
}
