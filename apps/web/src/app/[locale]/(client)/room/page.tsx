'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { Lock, MessageSquare, Send } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Input } from '@/components/ui/input';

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
        const msgs = await apiClient.GET('/rooms/{id}/messages', {
          params: { path: { id: first.id } },
        });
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
    <div className="mx-auto max-w-3xl space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-[#E2DDD4] pb-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
            {t('roomTitle')}
          </h1>
          <p className="text-xs text-[#4A5759]">{t('roomResponseWindow')}</p>
        </div>
        <Badge variant="neutral">
          <Lock className="h-3 w-3" strokeWidth={1.5} aria-hidden="true" />
          <span>AES-256-GCM</span>
        </Badge>
      </header>

      <Card variant="elevated" className="min-h-[320px] space-y-3 p-5">
        {messages.length === 0 ? (
          <EmptyState
            icon={<MessageSquare className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />}
            title={t('roomEmpty')}
            className="border-none bg-transparent py-14"
          />
        ) : (
          messages.map((m) => (
            <div
              key={m.id}
              className="max-w-[85%] rounded-2xl rounded-bl-sm border border-[#E2DDD4] bg-[#F9F8F6] px-4 py-3 text-sm leading-relaxed text-[#1C2526]"
            >
              <p>{m.body}</p>
            </div>
          ))
        )}
      </Card>

      <form onSubmit={handleSend} className="flex gap-2.5">
        <Input
          type="text"
          aria-label={t('roomPlaceholder')}
          placeholder={t('roomPlaceholder')}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          className="flex-1 bg-white"
        />
        <Button type="submit" className="rounded-full">
          <Send className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
          <span>{t('roomSend')}</span>
        </Button>
      </form>
    </div>
  );
}
