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
    <div className="inline-flex items-center gap-1 rounded-lg border border-[#e2ddd4] bg-[#f2efe9] p-1" role="group" aria-label={t('languageLabel')}>
      {(['en', 'si', 'ta'] as const).map((code) => {
        const active = locale === code;
        return (
          <button
            key={code}
            type="button"
            onClick={() => onChange(code)}
            aria-pressed={active}
            className={`min-h-[36px] rounded-md px-2.5 text-xs font-medium transition-colors cursor-pointer ${
              active
                ? 'bg-white text-[#1c2526] shadow-xs'
                : 'text-[#4a5759] hover:text-[#1c2526]'
            }`}
          >
            {localeLabels[code]}
          </button>
        );
      })}
    </div>
  );
}
