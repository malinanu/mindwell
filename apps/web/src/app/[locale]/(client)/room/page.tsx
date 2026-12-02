'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type RoomMessage = components['schemas']['RoomMessage'];

export default function RoomPage() {
  const t = useTranslations('Care');
  const [roomId, setRoomId] = useState<string | null>(null);
  const [messages, setMessages] = useState<RoomMessage[]>([]);
  const [draft, setDraft] = useState('');

  useEffect(() => {
    void (async () => {
      const rooms = await apiClient.GET('/rooms');
      const first = rooms.data?.rooms?.[0];
      if (first) {
        setRoomId(first.id);
        const msgs = await apiClient.GET('/rooms/{id}/messages', { params: { path: { id: first.id } } });
        if (msgs.data) setMessages(msgs.data.messages);
      }
    })();
  }, []);

  async function handleSend(e: FormEvent) {
    e.preventDefault();
    if (!roomId || !draft.trim()) return;
    const { data } = await apiClient.POST('/rooms/{id}/messages', {
      params: { path: { id: roomId } },
      body: { body: draft.trim(), kind: 'text' },
    });
    if (data) {
      setMessages((prev) => [...prev, data]);
      setDraft('');
    }
  }

  return (
    <main className="mx-auto max-w-2xl space-y-4 px-3 py-8">
      <header>
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('roomTitle')}</h1>
        <p className="text-xs text-[#4a5759]">{t('roomResponseWindow')}</p>
      </header>

      <Card className="border-[#e2ddd4] bg-white p-4 space-y-3 min-h-[280px]">
        {messages.map((m) => (
          <div key={m.id} className="rounded-lg bg-[#faf8f5] p-3 text-sm text-[#1c2526]">
            <p>{m.body}</p>
          </div>
        ))}
      </Card>

      <form onSubmit={handleSend} className="flex gap-2">
        <input
          type="text"
          aria-label={t('roomPlaceholder')}
          placeholder={t('roomPlaceholder')}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          className="flex-1 rounded-lg border border-[#d6cfc2] bg-white px-3 py-2 text-sm text-[#1c2526]"
        />
        <Button type="submit">{t('roomSend')}</Button>
      </form>
    </main>
  );
}
