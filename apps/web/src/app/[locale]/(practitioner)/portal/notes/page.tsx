'use client';

import { useState, type FormEvent } from 'react';
import { CheckCircle2 } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';

export default function ClinicalNotesPage() {
  const t = useTranslations('Wave56');
  const [appointmentId, setAppointmentId] = useState('');
  const [body, setBody] = useState('');
  const [noteId, setNoteId] = useState<string | null>(null);
  const [statusMessage, setStatusMessage] = useState('');

  async function handleSaveDraft(e: FormEvent) {
    e.preventDefault();
    if (!appointmentId.trim()) return;
    setStatusMessage('');
    const { data } = await apiClient.POST('/appointments/{id}/notes', {
      params: { path: { id: appointmentId.trim() } },
      body: { format: 'soap', body },
    });
    if (data) {
      setNoteId(data.id);
      setStatusMessage(t('noteDraftSaved'));
    }
  }

  async function handleSign() {
    if (!noteId) return;
    setStatusMessage('');
    await apiClient.POST('/notes/{id}/sign', { params: { path: { id: noteId } } });
    setStatusMessage(t('noteSigned'));
  }

  return (
    <div className="mx-auto max-w-3xl">
      <Card variant="elevated" className="space-y-5 p-6 sm:p-8">
        <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('notesTitle')}</h1>

        <form onSubmit={handleSaveDraft} className="space-y-4">
          <div className="space-y-1.5">
            <label htmlFor="note-appointment-id" className="block text-sm font-medium text-[#1C2526]">
              {t('appointmentIdLabel')}
            </label>
            <Input
              id="note-appointment-id"
              type="text"
              aria-label={t('appointmentIdLabel')}
              placeholder={t('appointmentIdPlaceholder')}
              value={appointmentId}
              onChange={(e) => setAppointmentId(e.target.value)}
              className="font-mono"
            />
          </div>

          <div className="space-y-1.5">
            <label htmlFor="note-soap-body" className="block text-sm font-medium text-[#1C2526]">
              {t('notesTitle')}
            </label>
            <Textarea
              id="note-soap-body"
              rows={7}
              aria-label={t('notesTitle')}
              value={body}
              onChange={(e) => setBody(e.target.value)}
            />
          </div>

          {statusMessage && (
            <p role="status" className="flex items-center gap-2 text-sm font-medium text-[#164E47]">
              <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
              <span>{statusMessage}</span>
            </p>
          )}

          <div className="flex flex-wrap gap-2.5">
            <Button type="submit" className="rounded-full">
              {t('saveDraft')}
            </Button>
            {noteId && (
              <Button type="button" variant="outline" className="rounded-full" onClick={handleSign}>
                {t('signNote')}
              </Button>
            )}
          </div>
        </form>
      </Card>
    </div>
  );
}
