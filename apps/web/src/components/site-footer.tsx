import { Phone, ShieldCheck } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { LanguageSwitcher } from '@/components/language-switcher';

export function SiteFooter() {
  const tCommon = useTranslations('Common');
  const tFooter = useTranslations('Footer');
  const tCrisis = useTranslations('Crisis');

  return (
    <footer className="border-t border-[#E2DDD4] bg-[#F1EFEA] text-[#1C2526]">
      <div className="mx-auto max-w-7xl px-4 py-14 sm:px-6 lg:py-16">
        <div className="grid gap-10 md:grid-cols-12">
          <div className="space-y-4 md:col-span-5">
            <div className="flex items-center gap-2.5">
              <span
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-[#164E47] text-white"
                aria-hidden="true"
              >
                <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none">
                  <path
                    d="M6 19V11.5C6 8.186 8.686 5.5 12 5.5C15.314 5.5 18 8.186 18 11.5V19"
                    stroke="#F9F8F6"
                    strokeWidth="1.75"
                    strokeLinecap="round"
                  />
                  <path
                    d="M12 18C12 14.5 10 12.2 8 11.5C10 11.5 12 12.6 12 15.3C12 12.6 14 11.5 16 11.5C14 12.2 12 14.5 12 18Z"
                    fill="#B85D3B"
                  />
                </svg>
              </span>
              <span className="text-base font-semibold tracking-tight">{tCommon('brand')}</span>
            </div>
            <p className="max-w-sm text-sm leading-relaxed text-[#4A5759]">
              {tCommon('tagline')}
            </p>
            <div className="inline-flex items-start gap-2 rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] px-3.5 py-2.5 text-xs text-[#4A5759]">
              <ShieldCheck
                className="mt-0.5 h-4 w-4 shrink-0 text-[#164E47]"
                strokeWidth={1.5}
                aria-hidden="true"
              />
              <span>{tFooter('pdpaSummary')}</span>
            </div>
          </div>

          <div className="space-y-3 md:col-span-3">
            <h2 className="text-xs font-semibold uppercase tracking-wider text-[#4A5759]">
              {tFooter('platformHeading')}
            </h2>
            <ul className="space-y-2.5 text-sm">
              <li>
                <Link href="/practitioners" className="text-[#1C2526] hover:text-[#164E47] hover:underline">
                  {tCommon('nav.practitioners')}
                </Link>
              </li>
              <li>
                <Link href="/articles" className="text-[#1C2526] hover:text-[#164E47] hover:underline">
                  {tCommon('nav.resources')}
                </Link>
              </li>
              <li>
                <Link href="/privacy" className="text-[#1C2526] hover:text-[#164E47] hover:underline">
                  {tCommon('nav.privacy')}
                </Link>
              </li>
              <li>
                <Link href="/portal/apply" className="text-[#1C2526] hover:text-[#164E47] hover:underline">
                  {tFooter('applyPractitioner')}
                </Link>
              </li>
            </ul>
          </div>

          <div className="space-y-3 md:col-span-4">
            <h2 className="text-xs font-semibold uppercase tracking-wider text-[#9E2A2B]">
              {tFooter('crisisHeading')}
            </h2>
            <ul className="space-y-2 text-xs text-[#4A5759] tabular-nums">
              <li>
                <a href="tel:1333" className="inline-flex items-center gap-1.5 hover:text-[#1C2526]">
                  <Phone className="h-3.5 w-3.5 text-[#9E2A2B]" strokeWidth={1.5} aria-hidden="true" />
                  <span>{tCrisis('lines.cccline')}</span>
                </a>
              </li>
              <li>
                <a href="tel:1926" className="inline-flex items-center gap-1.5 hover:text-[#1C2526]">
                  <Phone className="h-3.5 w-3.5 text-[#9E2A2B]" strokeWidth={1.5} aria-hidden="true" />
                  <span>{tCrisis('lines.nimh')}</span>
                </a>
              </li>
              <li>
                <a href="tel:0112692909" className="inline-flex items-center gap-1.5 hover:text-[#1C2526]">
                  <Phone className="h-3.5 w-3.5 text-[#9E2A2B]" strokeWidth={1.5} aria-hidden="true" />
                  <span>{tCrisis('lines.sumithrayo')}</span>
                </a>
              </li>
            </ul>
          </div>
        </div>

        <div className="mt-12 flex flex-wrap items-center justify-between gap-4 border-t border-[#E2DDD4] pt-6 text-xs text-[#4A5759]">
          <p>{tFooter('copyright')}</p>
          <LanguageSwitcher />
        </div>
      </div>
    </footer>
  );
}
