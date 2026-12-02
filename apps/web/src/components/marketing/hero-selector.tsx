'use client';

import { useState } from 'react';
import {
  ArrowUpRight,
  Buildings,
  GraduationCap,
  User,
  Users,
} from '@phosphor-icons/react';
import { motion } from 'motion/react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { cn } from '@/lib/utils';

type CarePathId = 'individual' | 'couples' | 'young_adult' | 'sponsored';

const CARE_PATHS: Array<{
  id: CarePathId;
  href: string;
  Icon: typeof User;
  accent: string;
}> = [
  { id: 'individual', href: '/get-started?path=individual', Icon: User, accent: 'bg-[#164E47] text-white' },
  { id: 'couples', href: '/get-started?path=couples', Icon: Users, accent: 'bg-[#B85D3B]/15 text-[#8F4124]' },
  { id: 'young_adult', href: '/get-started?path=young-adult', Icon: GraduationCap, accent: 'bg-[#164E47]/10 text-[#164E47]' },
  { id: 'sponsored', href: '/enroll', Icon: Buildings, accent: 'bg-[#F1EFEA] text-[#1C2526]' },
];

export function HeroSelector() {
  const t = useTranslations('Marketing');
  const [selected, setSelected] = useState<CarePathId>('individual');
  const activeOption = CARE_PATHS.find((item) => item.id === selected) ?? CARE_PATHS[0];

  return (
    <div className="space-y-4">
      <p className="text-xs font-semibold uppercase tracking-[0.14em] text-[#4A5759]">
        {t('selectorPrompt')}
      </p>

      <div
        role="radiogroup"
        aria-label={t('selectorPrompt')}
        className="grid grid-cols-1 gap-2.5 sm:grid-cols-2"
      >
        {CARE_PATHS.map(({ id, Icon, accent }) => {
          const isSelected = selected === id;
          return (
            <button
              key={id}
              type="button"
              role="radio"
              aria-checked={isSelected}
              onClick={() => setSelected(id)}
              className={cn(
                'group relative flex items-center gap-3.5 rounded-2xl border p-3.5 text-left transition-all duration-200 ease-[cubic-bezier(0.32,0.72,0,1)] active:scale-[0.98] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] cursor-pointer',
                isSelected
                  ? 'border-[#164E47] bg-white shadow-[0_12px_28px_-14px_rgba(22,78,71,0.28)]'
                  : 'border-[#E2DDD4] bg-white/70 hover:border-[#164E47]/45 hover:bg-white',
              )}
            >
              {isSelected ? (
                <motion.span
                  layoutId="hero-care-path-ring"
                  transition={{ type: 'spring', stiffness: 260, damping: 24 }}
                  className="pointer-events-none absolute inset-0 rounded-2xl ring-2 ring-[#164E47]/20"
                  aria-hidden="true"
                />
              ) : null}
              <span
                className={cn(
                  'relative flex h-10 w-10 shrink-0 items-center justify-center rounded-xl transition-transform duration-200 group-hover:scale-105',
                  accent,
                )}
              >
                <Icon className="h-5 w-5" weight="light" aria-hidden="true" />
              </span>
              <span className="relative min-w-0">
                <span className="block text-sm font-semibold text-[#1C2526]">
                  {t(`selector.${id}.title`)}
                </span>
                <span className="block text-xs text-[#4A5759]">
                  {t(`selector.${id}.subtitle`)}
                </span>
              </span>
            </button>
          );
        })}
      </div>

      <div className="flex flex-wrap items-center gap-3 pt-1">
        <Link
          href={activeOption.href}
          className="group inline-flex min-h-[50px] items-center gap-3 whitespace-nowrap rounded-full bg-[#164E47] py-2 pl-6 pr-2 text-sm font-medium text-white shadow-[0_8px_24px_-8px_rgba(22,78,71,0.5)] transition-all duration-300 ease-[cubic-bezier(0.32,0.72,0,1)] hover:bg-[#103D37] active:scale-[0.98]"
        >
          <span>
            {selected === 'sponsored' ? t('selector.sponsoredCta') : t('ctaPrimary')}
          </span>
          <span className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-white/15 transition-transform duration-300 ease-[cubic-bezier(0.32,0.72,0,1)] group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:scale-105">
            <ArrowUpRight className="h-4 w-4" weight="light" aria-hidden="true" />
          </span>
        </Link>

        <Link
          href="/practitioners"
          className="inline-flex min-h-[50px] items-center whitespace-nowrap rounded-full border border-[#D6CFC2] bg-white px-6 py-2.5 text-sm font-medium text-[#1C2526] transition-all duration-200 hover:border-[#164E47] hover:bg-[#F1EFEA] active:scale-[0.98]"
        >
          {t('ctaSecondary')}
        </Link>
      </div>
    </div>
  );
}
