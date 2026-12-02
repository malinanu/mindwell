'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function OtpPage() {
  const t = useTranslations('Auth');
  const router = useRouter();

  const [phone, setPhone] = useState('');
  const [code, setCode] = useState('');
  const [sent, setSent] = useState(false);
  const [error, setError] = useState('');

  async function handleSend(e: FormEvent) {
    e.preventDefault();
    setError('');
    const { error: apiErr } = await apiClient.POST('/auth/otp/send', {
      body: { phone: phone.trim(), purpose: 'login' },
    });
    if (apiErr) {
      setError(apiErr.error?.message ?? t('errorGeneric'));
      return;
    }
    setSent(true);
  }

  async function handleVerify(e: FormEvent) {
    e.preventDefault();
    setError('');
    const { data, error: apiErr } = await apiClient.POST('/auth/otp/verify', {
      body: { phone: phone.trim(), code: code.trim(), purpose: 'login' },
    });
    if (apiErr || !data) {
      setError(apiErr?.error?.message ?? t('errorGeneric'));
      return;
    }
    router.push(data.mfa_required ? '/auth/mfa' : '/dashboard');
  }

  return (
    <main className="mx-auto max-w-md px-4 py-12">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('otpTitle')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('otpSubtitle')}</p>

        <form onSubmit={sent ? handleVerify : handleSend} className="mt-6 space-y-4">
          <div>
            <label htmlFor="otp-phone" className="block text-sm font-medium text-[#1c2526]">
              {t('phoneLabel')}
            </label>
            <input
              id="otp-phone"
              type="tel"
              required
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="+94771234567"
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          {sent && (
            <div>
              <label htmlFor="otp-code" className="block text-sm font-medium text-[#1c2526]">
                {t('otpCodeLabel')}
              </label>
              <input
                id="otp-code"
                type="text"
                inputMode="numeric"
                required
                value={code}
                onChange={(e) => setCode(e.target.value)}
                className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
              />
            </div>
          )}

          {error && (
            <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-800">
              {error}
            </p>
          )}

          <Button type="submit" className="w-full">
            {sent ? t('verifyOtp') : t('sendOtp')}
          </Button>
        </form>
      </Card>
    </main>
  );
}
