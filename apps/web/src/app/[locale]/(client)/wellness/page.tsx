'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function WellnessPage() {
  const t = useTranslations('Wave56');
  const [mood, setMood] = useState(3);
  const [journal, setJournal] = useState('');

  async function handleMood(e: FormEvent) {
    e.preventDefault();
    await apiClient.POST('/mood', { body: { value: mood, shared: false } });
  }

  async function handleJournal(e: FormEvent) {
    e.preventDefault();
    if (!journal.trim()) return;
    await apiClient.POST('/journal', { body: { body: journal.trim(), shared: false } });
    setJournal('');
  }

  return (
    <main className="mx-auto max-w-3xl space-y-6 px-4 py-10">
      <h1 className="text-2xl font-semibold text-[#1c2526]">{t('wellnessTitle')}</h1>

      <Card className="border-[#e2ddd4] bg-white p-6">
        <form onSubmit={handleMood} className="space-y-3">
          <label htmlFor="mood-range" className="block text-sm font-medium text-[#1c2526]">
            {t('moodLabel')}: {mood}
          </label>
          <input
            id="mood-range"
            type="range"
            min={1}
            max={5}
            value={mood}
            onChange={(e) => setMood(Number(e.target.value))}
            className="w-full"
          />
          <Button type="submit">{t('saveMood')}</Button>
        </form>
      </Card>

      <Card className="border-[#e2ddd4] bg-white p-6">
        <form onSubmit={handleJournal} className="space-y-3">
          <label htmlFor="journal-body" className="block text-sm font-medium text-[#1c2526]">
            {t('journalLabel')}
          </label>
          <textarea
            id="journal-body"
            rows={4}
            value={journal}
            onChange={(e) => setJournal(e.target.value)}
            className="w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] p-3 text-sm text-[#1c2526]"
          />
          <Button type="submit">{t('saveJournal')}</Button>
        </form>
      </Card>
    </main>
  );
}
