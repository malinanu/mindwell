'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { CheckCircle2, Lock } from 'lucide-react';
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
    <div className="mx-auto max-w-2xl">
      <Card variant="elevated" className="space-y-6 p-6 sm:p-8">
        <div className="space-y-1.5">
          <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('title')}</h1>
          <p className="text-sm text-[#4A5759]">{t('subtitle')}</p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="divide-y divide-[#E2DDD4] rounded-2xl border border-[#E2DDD4] bg-[#F9F8F6] px-4">
            <label className="flex min-h-[52px] items-center justify-between gap-3 py-3 text-sm text-[#1C2526] cursor-pointer">
              <span>{t('sms')}</span>
              <input
                type="checkbox"
                checked={smsEnabled}
                onChange={(e) => setSmsEnabled(e.target.checked)}
                className="h-4 w-4 accent-[#164E47]"
              />
            </label>

            <label className="flex min-h-[52px] items-center justify-between gap-3 py-3 text-sm text-[#1C2526] cursor-pointer">
              <span>{t('email')}</span>
              <input
                type="checkbox"
                checked={emailEnabled}
                onChange={(e) => setEmailEnabled(e.target.checked)}
                className="h-4 w-4 accent-[#164E47]"
              />
            </label>

            <label className="flex min-h-[52px] items-center justify-between gap-3 py-3 text-sm text-[#1C2526] cursor-pointer">
              <span>{t('push')}</span>
              <input
                type="checkbox"
                checked={pushEnabled}
                onChange={(e) => setPushEnabled(e.target.checked)}
                className="h-4 w-4 accent-[#164E47]"
              />
            </label>

            <label className="flex min-h-[52px] items-center justify-between gap-3 py-3 text-sm text-[#1C2526] cursor-pointer">
              <span>{t('quietHours')}</span>
              <input
                type="checkbox"
                checked={quietHours}
                onChange={(e) => setQuietHours(e.target.checked)}
                className="h-4 w-4 accent-[#164E47]"
              />
            </label>
          </div>

          <div className="flex items-start gap-3 rounded-xl border border-[#E2DDD4] bg-[#F1EFEA] p-4">
            <Lock className="mt-0.5 h-4 w-4 shrink-0 text-[#164E47]" strokeWidth={1.5} aria-hidden="true" />
            <div>
              <h2 className="text-sm font-semibold text-[#1C2526]">{t('mandatoryTitle')}</h2>
              <p className="mt-1 text-xs text-[#4A5759]">{t('mandatoryBody')}</p>
            </div>
          </div>

          {saved && (
            <p role="status" className="flex items-center gap-2 text-sm font-medium text-[#164E47]">
              <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
              <span>{t('saved')}</span>
            </p>
          )}

          <Button type="submit" className="rounded-full">
            {t('save')}
          </Button>
        </form>
      </Card>
    </div>
  );
}
