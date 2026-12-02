'use client';

import { useEffect, useState } from 'react';
import { Calendar } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Skeleton } from '@/components/ui/skeleton';

type Appointment = components['schemas']['Appointment'];

export default function AppointmentsPage() {
  const t = useTranslations('Care');
  const [items, setItems] = useState<Appointment[]>([]);
  const [loading, setLoading] = useState(true);

  async function loadAppointments() {
    setLoading(true);
    try {
      const { data } = await apiClient.GET('/appointments');
      if (data) setItems(data.appointments);
    } finally {
      setLoading(false);
    }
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
    <div className="mx-auto max-w-3xl space-y-6">
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
        {t('appointmentsTitle')}
      </h1>

      {loading ? (
        <div className="space-y-3">
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-24 w-full" />
        </div>
      ) : items.length === 0 ? (
        <EmptyState
          icon={<Calendar className="h-6 w-6" strokeWidth={1.5} aria-hidden="true" />}
          title={t('appointmentsEmpty')}
        />
      ) : (
        <div className="space-y-3">
          {items.map((a) => (
            <Card
              key={a.id}
              variant="elevated"
              className="flex flex-wrap items-center justify-between gap-4 p-5"
            >
              <div className="space-y-1.5">
                <div className="flex items-center gap-2">
                  <span className="text-sm font-semibold uppercase tracking-wide text-[#1C2526]">
                    {a.modality.replace(/_/g, ' ')}
                  </span>
                  <Badge variant={a.status === 'booked' ? 'clinical' : 'neutral'}>
                    {a.status}
                  </Badge>
                </div>
                <p className="text-xs text-[#4A5759] tabular-nums">{a.starts_at}</p>
              </div>
              {a.status === 'booked' && (
                <Button size="sm" variant="outline" onClick={() => handleCancel(a.id)}>
                  {t('appointmentsCancel')}
                </Button>
              )}
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
