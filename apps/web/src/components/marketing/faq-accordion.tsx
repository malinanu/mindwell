'use client';

import { useState } from 'react';
import { Plus } from '@phosphor-icons/react';
import { AnimatePresence, motion } from 'motion/react';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';

const FAQ_KEYS = ['q1', 'q2', 'q3', 'q4', 'q5', 'q6'] as const;

export function FaqAccordion() {
  const t = useTranslations('Marketing');
  const [openKey, setOpenKey] = useState<string>('q1');

  return (
    <div className="divide-y divide-[#E2DDD4] rounded-[1.75rem] border border-[#E2DDD4] bg-white px-6 sm:px-8">
      {FAQ_KEYS.map((key) => {
        const isOpen = openKey === key;
        const panelId = `faq-panel-${key}`;
        return (
          <div key={key} className="py-5">
            <button
              type="button"
              aria-expanded={isOpen}
              aria-controls={panelId}
              onClick={() => setOpenKey(isOpen ? '' : key)}
              className="flex w-full items-center justify-between gap-4 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] rounded-lg cursor-pointer"
            >
              <span className="text-base font-semibold text-[#1C2526] sm:text-lg">
                {t(`faq.items.${key}.question`)}
              </span>
              <span
                className={cn(
                  'inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-[#E2DDD4] bg-[#F9F8F6] text-[#164E47] transition-transform duration-300 ease-[cubic-bezier(0.32,0.72,0,1)]',
                  isOpen && 'rotate-45 bg-[#164E47] text-white border-[#164E47]',
                )}
                aria-hidden="true"
              >
                <Plus className="h-4 w-4" weight="light" />
              </span>
            </button>

            <AnimatePresence initial={false}>
              {isOpen ? (
                <motion.div
                  id={panelId}
                  initial={{ opacity: 0, height: 0 }}
                  animate={{ opacity: 1, height: 'auto' }}
                  exit={{ opacity: 0, height: 0 }}
                  transition={{ duration: 0.28, ease: [0.32, 0.72, 0, 1] }}
                  className="overflow-hidden"
                >
                  <p className="pt-3 pr-10 text-sm leading-relaxed text-[#4A5759] sm:text-base">
                    {t(`faq.items.${key}.answer`)}
                  </p>
                </motion.div>
              ) : null}
            </AnimatePresence>
          </div>
        );
      })}
    </div>
  );
}
