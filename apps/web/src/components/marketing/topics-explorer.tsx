'use client';

import { useState } from 'react';
import { ArrowUpRight } from '@phosphor-icons/react';
import { AnimatePresence, motion } from 'motion/react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { cn } from '@/lib/utils';

const TOPIC_KEYS = [
  'anxiety',
  'depression',
  'burnout',
  'grief',
  'relationships',
  'trauma',
  'sleep',
  'transitions',
] as const;

type TopicKey = (typeof TOPIC_KEYS)[number];

export function TopicsExplorer() {
  const t = useTranslations('Marketing');
  const [active, setActive] = useState<TopicKey>('anxiety');

  return (
    <div className="rounded-[2rem] bg-[#164E47]/[0.04] p-2 ring-1 ring-[#164E47]/10">
      <div className="rounded-[calc(2rem-0.5rem)] border border-[#E2DDD4] bg-white p-6 shadow-[inset_0_1px_0_rgba(255,255,255,0.85)] sm:p-10">
        <div className="grid gap-8 lg:grid-cols-12 lg:items-center">
          <div className="space-y-4 lg:col-span-7">
            <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[#164E47]">
              {t('topics.eyebrow')}
            </p>
            <h2
              id="topics-heading"
              className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl"
            >
              {t('topics.title')}
            </h2>
            <p className="max-w-[58ch] text-sm leading-relaxed text-[#4A5759] sm:text-base">
              {t('topics.subtitle')}
            </p>

            <div
              role="tablist"
              aria-label={t('topics.title')}
              className="flex flex-wrap gap-2 pt-2"
            >
              {TOPIC_KEYS.map((key) => {
                const isSelected = active === key;
                return (
                  <button
                    key={key}
                    type="button"
                    role="tab"
                    aria-selected={isSelected}
                    onClick={() => setActive(key)}
                    className={cn(
                      'relative rounded-full px-4 py-2 text-sm font-medium transition-colors duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] cursor-pointer',
                      isSelected
                        ? 'text-white'
                        : 'border border-[#E2DDD4] bg-[#F9F8F6] text-[#1C2526] hover:border-[#164E47]/45 hover:bg-[#F1EFEA]',
                    )}
                  >
                    {isSelected ? (
                      <motion.span
                        layoutId="topic-active-pill"
                        transition={{ type: 'spring', stiffness: 260, damping: 24 }}
                        className="absolute inset-0 rounded-full bg-[#164E47]"
                        aria-hidden="true"
                      />
                    ) : null}
                    <span className="relative z-10">{t(`topics.items.${key}.label`)}</span>
                  </button>
                );
              })}
            </div>
          </div>

          <div className="lg:col-span-5">
            <div className="rounded-2xl border border-[#E2DDD4] bg-[#F9F8F6] p-6 sm:p-7">
              <AnimatePresence mode="wait">
                <motion.div
                  key={active}
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -6 }}
                  transition={{ duration: 0.2, ease: [0.32, 0.72, 0, 1] }}
                  className="space-y-4"
                >
                  <p className="text-xs font-semibold uppercase tracking-[0.14em] text-[#B85D3B]">
                    {t('topics.focusLabel')}
                  </p>
                  <h3 className="text-xl font-semibold text-[#1C2526]">
                    {t(`topics.items.${active}.label`)}
                  </h3>
                  <p className="text-sm leading-relaxed text-[#4A5759]">
                    {t(`topics.items.${active}.desc`)}
                  </p>
                  <div className="pt-2">
                    <Link
                      href="/practitioners"
                      className="group inline-flex items-center gap-2 text-sm font-semibold text-[#164E47] hover:underline"
                    >
                      <span>{t('topics.cta')}</span>
                      <ArrowUpRight
                        className="h-4 w-4 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5"
                        weight="light"
                        aria-hidden="true"
                      />
                    </Link>
                  </div>
                </motion.div>
              </AnimatePresence>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
