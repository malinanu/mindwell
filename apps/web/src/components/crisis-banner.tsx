'use client';

import { useState } from 'react';
import { PhoneCall, ShieldAlert, X } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Button } from '@/components/ui/button';

export function CrisisBanner() {
  const tCommon = useTranslations('Common');
  const tCrisis = useTranslations('Crisis');
  const [open, setOpen] = useState(false);

  return (
    <>
      <div className="border-b border-[#e2ddd4] bg-[#f2efe9] px-4 py-2 text-xs text-[#1c2526]">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-2">
          <p className="flex items-center gap-2 text-[#4a5759]">
            <ShieldAlert className="h-4 w-4 shrink-0 text-[#9e2a2b]" aria-hidden="true" />
            <span>{tCommon('notEmergency')}</span>
          </p>
          <Button
            type="button"
            variant="crisis"
            size="sm"
            onClick={() => setOpen(true)}
            aria-haspopup="dialog"
          >
            <PhoneCall className="h-3.5 w-3.5" aria-hidden="true" />
            {tCommon('getHelpNow')}
          </Button>
        </div>
      </div>

      {open && (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="crisis-dialog-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        >
          <div className="w-full max-w-lg rounded-2xl border border-[#e2ddd4] bg-[#faf8f5] p-6 shadow-xl">
            <div className="flex items-start justify-between gap-4">
              <h2 id="crisis-dialog-title" className="text-xl font-semibold text-[#1c2526]">
                {tCrisis('title')}
              </h2>
              <button
                type="button"
                onClick={() => setOpen(false)}
                aria-label={tCrisis('close')}
                className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-lg text-[#4a5759] hover:bg-[#f2efe9] cursor-pointer"
              >
                <X className="h-5 w-5" aria-hidden="true" />
              </button>
            </div>
            <p className="mt-3 text-sm text-[#4a5759]">{tCrisis('notice')}</p>
            <ul className="mt-5 space-y-2.5 text-sm font-medium text-[#1c2526]">
              <li className="rounded-lg border border-[#e2ddd4] bg-white px-4 py-3">
                {tCrisis('lines.cccline')}
              </li>
              <li className="rounded-lg border border-[#e2ddd4] bg-white px-4 py-3">
                {tCrisis('lines.nimh')}
              </li>
              <li className="rounded-lg border border-[#e2ddd4] bg-white px-4 py-3">
                {tCrisis('lines.sumithrayo')}
              </li>
              <li className="rounded-lg border border-[#e2ddd4] bg-white px-4 py-3">
                {tCrisis('lines.suwaseriya')}
              </li>
              <li className="rounded-lg border border-[#e2ddd4] bg-white px-4 py-3">
                {tCrisis('lines.police')}
              </li>
            </ul>
            <div className="mt-6 flex justify-end">
              <Button type="button" variant="secondary" onClick={() => setOpen(false)}>
                {tCrisis('close')}
              </Button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
