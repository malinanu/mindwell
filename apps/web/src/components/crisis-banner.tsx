'use client';

import { useCallback, useEffect, useRef, useState } from 'react';
import { Phone, PhoneCall, ShieldAlert, X } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';

type HelpLine = components['schemas']['HelpLine'];

const CRISIS_LINES = [
  { key: 'cccline', tel: '1333' },
  { key: 'nimh', tel: '1926' },
  { key: 'sumithrayo', tel: '0112692909' },
  { key: 'suwaseriya', tel: '1990' },
  { key: 'police', tel: '119' },
] as const;

export function CrisisBanner() {
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const tCommon = useTranslations('Common');
  const tCrisis = useTranslations('Crisis');
  const [open, setOpen] = useState(false);
  const [liveNotice, setLiveNotice] = useState<string | null>(null);
  const [liveLines, setLiveLines] = useState<HelpLine[] | null>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const closeButtonRef = useRef<HTMLButtonElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);

  const closeModal = useCallback(() => {
    setOpen(false);
    requestAnimationFrame(() => {
      triggerRef.current?.focus();
    });
  }, []);

  useEffect(() => {
    if (!open) return;
    let active = true;
    void (async () => {
      try {
        const { data } = await apiClient.GET('/help/resources', {
          params: { query: { locale } },
        });
        if (!active || !data) return;
        if (data.not_emergency_notice) setLiveNotice(data.not_emergency_notice);
        if (data.lines && data.lines.length > 0) setLiveLines(data.lines);
      } catch {
        // Fallback to static localised CRISIS_LINES
      }
    })();
    return () => {
      active = false;
    };
  }, [open, locale]);

  useEffect(() => {
    if (!open) return;
    closeButtonRef.current?.focus();
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        closeModal();
        return;
      }

      if (event.key === 'Tab' && dialogRef.current) {
        const focusable = dialogRef.current.querySelectorAll<HTMLElement>(
          'a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])',
        );
        if (focusable.length === 0) return;
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (event.shiftKey && document.activeElement === first) {
          event.preventDefault();
          last?.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault();
          first?.focus();
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      document.body.style.overflow = prevOverflow;
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [open, closeModal]);

  return (
    <>
      <div className="border-b border-[#E2DDD4] bg-[#F1EFEA] px-4 py-2 text-xs text-[#1C2526]">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-2">
          <p className="flex items-center gap-2 text-[#4A5759]">
            <ShieldAlert
              className="h-4 w-4 shrink-0 text-[#9E2A2B]"
              strokeWidth={1.5}
              aria-hidden="true"
            />
            <span>{tCommon('notEmergency')}</span>
          </p>
          <Button
            ref={triggerRef}
            type="button"
            variant="crisis"
            size="sm"
            className="rounded-full"
            onClick={() => setOpen(true)}
            aria-haspopup="dialog"
            aria-expanded={open}
          >
            <PhoneCall className="h-3.5 w-3.5" strokeWidth={1.5} aria-hidden="true" />
            {tCommon('getHelpNow')}
          </Button>
        </div>
      </div>

      {open && (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="crisis-dialog-title"
          onClick={closeModal}
          className="fixed inset-0 z-50 flex items-center justify-center bg-[#1C2526]/55 p-4 backdrop-blur-xs"
        >
          <div
            ref={dialogRef}
            onClick={(e) => e.stopPropagation()}
            className="w-full max-w-lg rounded-[2rem] bg-[#164E47]/[0.06] p-1.5 ring-1 ring-white/20 shadow-2xl"
          >
            <div className="rounded-[calc(2rem-0.375rem)] border border-[#E2DDD4] bg-[#F9F8F6] p-6 sm:p-7">
              <div className="flex items-start justify-between gap-4">
                <div className="flex items-center gap-3">
                  <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-[#9E2A2B]/10 text-[#9E2A2B]">
                    <ShieldAlert className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
                  </span>
                  <h2 id="crisis-dialog-title" className="text-xl font-semibold text-[#1C2526]">
                    {tCrisis('title')}
                  </h2>
                </div>
                <button
                  ref={closeButtonRef}
                  type="button"
                  onClick={closeModal}
                  aria-label={tCrisis('close')}
                  className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-xl text-[#4A5759] transition-colors hover:bg-[#F1EFEA] hover:text-[#1C2526] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] cursor-pointer"
                >
                  <X className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
                </button>
              </div>

              <p className="mt-3 text-sm leading-relaxed text-[#4A5759]">
                {liveNotice ?? tCrisis('notice')}
              </p>

              <ul className="mt-5 space-y-2.5 text-sm font-medium text-[#1C2526]">
                {liveLines
                  ? liveLines.map((line) => (
                      <li key={`${line.number}-${line.label}`}>
                        <a
                          href={`tel:${line.number.replace(/\s+/g, '')}`}
                          className="flex min-h-[48px] items-center justify-between gap-3 rounded-xl border border-[#E2DDD4] bg-white px-4 py-3 tabular-nums transition-all duration-200 hover:border-[#9E2A2B]/40 hover:bg-[#9E2A2B]/[0.03] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#9E2A2B]"
                        >
                          <span>
                            {line.number} — {line.label}
                            {line.description ? ` (${line.description})` : ''}
                          </span>
                          <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[#9E2A2B]/10 text-[#9E2A2B]">
                            <Phone className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
                          </span>
                        </a>
                      </li>
                    ))
                  : CRISIS_LINES.map((line) => (
                      <li key={line.key}>
                        <a
                          href={`tel:${line.tel}`}
                          className="flex min-h-[48px] items-center justify-between gap-3 rounded-xl border border-[#E2DDD4] bg-white px-4 py-3 tabular-nums transition-all duration-200 hover:border-[#9E2A2B]/40 hover:bg-[#9E2A2B]/[0.03] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#9E2A2B]"
                        >
                          <span>{tCrisis(`lines.${line.key}`)}</span>
                          <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[#9E2A2B]/10 text-[#9E2A2B]">
                            <Phone className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
                          </span>
                        </a>
                      </li>
                    ))}
              </ul>

              <div className="mt-6 flex justify-end">
                <Button type="button" variant="secondary" onClick={closeModal}>
                  {tCrisis('close')}
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
