'use client';

import { useState, type FormEvent } from 'react';
import { CheckCircle2 } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Textarea } from '@/components/ui/textarea';

const MOOD_LEVELS = [1, 2, 3, 4, 5] as const;

export default function WellnessPage() {
  const t = useTranslations('Wave56');
  const [mood, setMood] = useState(3);
  const [journal, setJournal] = useState('');
  const [moodSaved, setMoodSaved] = useState(false);
  const [journalSaved, setJournalSaved] = useState(false);

  async function handleMood(e: FormEvent) {
    e.preventDefault();
    setMoodSaved(false);
    await apiClient.POST('/mood', { body: { value: mood, shared: false } });
    setMoodSaved(true);
  }

  async function handleJournal(e: FormEvent) {
    e.preventDefault();
    if (!journal.trim()) return;
    setJournalSaved(false);
    await apiClient.POST('/journal', { body: { body: journal.trim(), shared: false } });
    setJournal('');
    setJournalSaved(true);
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('wellnessTitle')}</h1>

      <Card variant="elevated">
        <form onSubmit={handleMood} className="space-y-4">
          <div className="flex items-center justify-between">
            <span className="text-sm font-medium text-[#1C2526]">{t('moodLabel')}</span>
            <span className="rounded-full bg-[#F1EFEA] px-3 py-1 text-xs font-semibold text-[#164E47] tabular-nums">
              {mood} / 5
            </span>
          </div>

          <div className="grid grid-cols-5 gap-2" role="group" aria-label={t('moodLabel')}>
            {MOOD_LEVELS.map((level) => {
              const active = mood === level;
              return (
                <button
                  key={level}
                  type="button"
                  aria-pressed={active}
                  onClick={() => {
                    setMood(level);
                    setMoodSaved(false);
                  }}
                  className={`min-h-[44px] rounded-xl border text-sm font-semibold tabular-nums transition-all cursor-pointer ${
                    active
                      ? 'border-[#164E47] bg-[#164E47] text-white shadow-[0_4px_12px_-4px_rgba(22,78,71,0.4)]'
                      : 'border-[#E2DDD4] bg-[#F9F8F6] text-[#1C2526] hover:border-[#164E47]/40 hover:bg-[#F1EFEA]'
                  }`}
                >
                  {level}
                </button>
              );
            })}
          </div>

          {moodSaved && (
            <p role="status" className="flex items-center gap-2 text-sm font-medium text-[#164E47]">
              <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
              <span>{t('moodSaved')}</span>
            </p>
          )}

          <Button type="submit" className="rounded-full">
            {t('saveMood')}
          </Button>
        </form>
      </Card>

      <Card variant="elevated">
        <form onSubmit={handleJournal} className="space-y-4">
          <label htmlFor="journal-body" className="block text-sm font-medium text-[#1C2526]">
            {t('journalLabel')}
          </label>
          <Textarea
            id="journal-body"
            rows={5}
            value={journal}
            onChange={(e) => {
              setJournal(e.target.value);
              setJournalSaved(false);
            }}
          />
          {journalSaved && (
            <p role="status" className="flex items-center gap-2 text-sm font-medium text-[#164E47]">
              <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
              <span>{t('journalSaved')}</span>
            </p>
          )}
          <Button type="submit" className="rounded-full">
            {t('saveJournal')}
          </Button>
        </form>
      </Card>
    </div>
  );
}
