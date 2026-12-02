'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function ClinicalNotesPage() {
  const t = useTranslations('Wave56');
  const [appointmentId, setAppointmentId] = useState('');
  const [body, setBody] = useState('');
  const [noteId, setNoteId] = useState<string | null>(null);

  async function handleSaveDraft(e: FormEvent) {
    e.preventDefault();
    if (!appointmentId.trim()) return;
    const { data } = await apiClient.POST('/appointments/{id}/notes', {
      params: { path: { id: appointmentId.trim() } },
      body: { format: 'soap', body },
    });
    if (data) setNoteId(data.id);
  }

  async function handleSign() {
    if (!noteId) return;
    await apiClient.POST('/notes/{id}/sign', { params: { path: { id: noteId } } });
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-10">
      <Card className="border-[#e2ddd4] bg-white p-6 space-y-4">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('notesTitle')}</h1>
        <form onSubmit={handleSaveDraft} className="space-y-4">
          <input
            type="text"
            aria-label="Appointment ID"
            placeholder="Appointment UUID"
            value={appointmentId}
            onChange={(e) => setAppointmentId(e.target.value)}
            className="w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
          />
          <textarea
            rows={6}
            aria-label={t('notesTitle')}
            value={body}
            onChange={(e) => setBody(e.target.value)}
            className="w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] p-3 text-sm text-[#1c2526]"
          />
          <div className="flex gap-2">
            <Button type="submit">{t('saveDraft')}</Button>
            {noteId && (
              <Button type="button" variant="outline" onClick={handleSign}>
                {t('signNote')}
              </Button>
            )}
          </div>
        </form>
      </Card>
    </main>
  );
}
