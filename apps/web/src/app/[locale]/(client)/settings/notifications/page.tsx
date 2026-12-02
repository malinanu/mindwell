'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function NotificationSettingsPage() {
  const t = useTranslations('Notifications');
  const [smsEnabled, setSmsEnabled] = useState(true);
  const [emailEnabled, setEmailEnabled] = useState(true);
  const [pushEnabled, setPushEnabled] = useState(true);
  const [quietHours, setQuietHours] = useState(true);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    void (async () => {
      const { data } = await apiClient.GET('/notifications/preferences');
      if (data) {
        setSmsEnabled(data.sms_enabled);
        setEmailEnabled(data.email_enabled);
        setPushEnabled(data.push_enabled);
        setQuietHours(data.quiet_hours_enabled);
      }
    })();
  }, []);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setSaved(false);
    const { data } = await apiClient.PUT('/notifications/preferences', {
      body: {
        sms_enabled: smsEnabled,
        email_enabled: emailEnabled,
        push_enabled: pushEnabled,
        quiet_hours_enabled: quietHours,
        crisis_locked: true,
        security_locked: true,
      },
    });
    if (data) {
      setSaved(true);
    }
  }

  return (
    <main className="mx-auto max-w-2xl px-4 py-10">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('title')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('subtitle')}</p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <label className="flex items-center gap-3 text-sm text-[#1c2526]">
            <input type="checkbox" checked={smsEnabled} onChange={(e) => setSmsEnabled(e.target.checked)} />
            <span>{t('sms')}</span>
          </label>

          <label className="flex items-center gap-3 text-sm text-[#1c2526]">
            <input type="checkbox" checked={emailEnabled} onChange={(e) => setEmailEnabled(e.target.checked)} />
            <span>{t('email')}</span>
          </label>

          <label className="flex items-center gap-3 text-sm text-[#1c2526]">
            <input type="checkbox" checked={pushEnabled} onChange={(e) => setPushEnabled(e.target.checked)} />
            <span>{t('push')}</span>
          </label>

          <label className="flex items-center gap-3 text-sm text-[#1c2526]">
            <input type="checkbox" checked={quietHours} onChange={(e) => setQuietHours(e.target.checked)} />
            <span>{t('quietHours')}</span>
          </label>

          <div className="rounded-lg border border-[#e2ddd4] bg-[#faf8f5] p-4">
            <h2 className="text-sm font-semibold text-[#1c2526]">{t('mandatoryTitle')}</h2>
            <p className="mt-1 text-xs text-[#4a5759]">{t('mandatoryBody')}</p>
          </div>

          {saved && (
            <p role="status" className="text-sm font-medium text-[#1d5b54]">
              {t('saved')}
            </p>
          )}

          <Button type="submit">{t('save')}</Button>
        </form>
      </Card>
    </main>
  );
}
