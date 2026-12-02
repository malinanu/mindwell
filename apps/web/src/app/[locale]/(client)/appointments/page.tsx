'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type Appointment = components['schemas']['Appointment'];

export default function AppointmentsPage() {
  const t = useTranslations('Care');
  const [items, setItems] = useState<Appointment[]>([]);

  async function loadAppointments() {
    const { data } = await apiClient.GET('/appointments');
    if (data) setItems(data.appointments);
  }

  useEffect(() => {
    void loadAppointments();
  }, []);

  async function handleCancel(id: string) {
    await apiClient.POST('/appointments/{id}/cancel', {
      params: { path: { id } },
      body: { reason: 'client_requested' },
    });
    await loadAppointments();
  }

  return (
    <main className="mx-auto max-w-3xl space-y-6 px-4 py-10">
      <h1 className="text-2xl font-semibold text-[#1c2526]">{t('appointmentsTitle')}</h1>
      <div className="space-y-3">
        {items.map((a) => (
          <Card key={a.id} className="flex flex-wrap items-center justify-between gap-3 border-[#e2ddd4] bg-white p-5">
            <div className="text-sm">
              <p className="font-medium text-[#1c2526]">
                {a.modality} · {a.status}
              </p>
              <p className="text-xs text-[#4a5759]">{a.starts_at}</p>
            </div>
            {a.status === 'booked' && (
              <Button size="sm" variant="outline" onClick={() => handleCancel(a.id)}>
                {t('appointmentsCancel')}
              </Button>
            )}
          </Card>
        ))}
      </div>
    </main>
  );
}
