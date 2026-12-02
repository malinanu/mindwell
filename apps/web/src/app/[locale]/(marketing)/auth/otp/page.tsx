'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { Link, useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { AuthSplitShell } from '@/components/auth-split-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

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
    try {
      const { data, error: apiErr } = await apiClient.POST('/auth/otp/verify', {
        body: { phone: phone.trim(), code: code.trim(), purpose: 'login' },
      });
      if (apiErr || !data) {
        setError(apiErr?.error?.message ?? t('errorGeneric'));
        return;
      }
      router.push(data.mfa_required ? '/auth/mfa' : '/dashboard');
    } catch {
      setError(t('errorServiceUnavailable'));
    }
  }

  return (
    <AuthSplitShell>
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('otpTitle')}</h1>
      <p className="mt-1.5 text-sm text-[#4A5759]">{t('otpSubtitle')}</p>

      <form onSubmit={sent ? handleVerify : handleSend} className="mt-6 space-y-4">
        <div className="space-y-1.5">
          <label htmlFor="otp-phone" className="block text-sm font-medium text-[#1C2526]">
            {t('phoneLabel')}
          </label>
          <Input
            id="otp-phone"
            type="tel"
            required
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
            placeholder="+94771234567"
          />
        </div>

        {sent && (
          <div className="space-y-1.5">
            <label htmlFor="otp-code" className="block text-sm font-medium text-[#1C2526]">
              {t('otpCodeLabel')}
            </label>
            <Input
              id="otp-code"
              type="text"
              inputMode="numeric"
              required
              value={code}
              onChange={(e) => setCode(e.target.value)}
              className="font-mono tabular-nums tracking-widest"
            />
          </div>
        )}

        {error && (
          <p role="alert" className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]">
            {error}
          </p>
        )}

        <Button type="submit" className="w-full rounded-full">
          {sent ? t('verifyOtp') : t('sendOtp')}
        </Button>
      </form>

      <div className="mt-6 border-t border-[#E2DDD4] pt-5 text-sm">
        <Link href="/auth/login" className="font-medium text-[#164E47] hover:underline">
          {t('linkToLogin')}
        </Link>
      </div>
    </AuthSplitShell>
  );
}
