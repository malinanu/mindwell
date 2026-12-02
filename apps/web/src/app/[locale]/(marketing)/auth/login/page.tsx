'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { Link, useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function LoginPage() {
  const t = useTranslations('Auth');
  const router = useRouter();

  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setSubmitting(true);
    try {
      const { data, error: apiErr } = await apiClient.POST('/auth/login', {
        body: { identifier: identifier.trim(), password },
      });
      if (apiErr || !data) {
        setError(apiErr?.error?.message ?? t('errorGeneric'));
        return;
      }
      if (data.mfa_required) {
        router.push('/auth/mfa');
        return;
      }
      if (data.user.active_role === 'practitioner') {
        router.push('/portal');
      } else if (data.user.active_role === 'client') {
        router.push('/dashboard');
      } else {
        router.push('/console');
      }
    } catch {
      setError(t('errorGeneric'));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="mx-auto max-w-md px-4 py-12">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('loginTitle')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('loginSubtitle')}</p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label htmlFor="login-identifier" className="block text-sm font-medium text-[#1c2526]">
              {t('identifierLabel')}
            </label>
            <input
              id="login-identifier"
              type="text"
              required
              autoComplete="username"
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526] focus:border-[#1d5b54] focus:outline-none focus:ring-2 focus:ring-[#1d5b54]/30"
            />
          </div>

          <div>
            <label htmlFor="login-password" className="block text-sm font-medium text-[#1c2526]">
              {t('passwordLabel')}
            </label>
            <input
              id="login-password"
              type="password"
              required
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526] focus:border-[#1d5b54] focus:outline-none focus:ring-2 focus:ring-[#1d5b54]/30"
            />
          </div>

          {error && (
            <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-800">
              {error}
            </p>
          )}

          <Button type="submit" disabled={submitting} className="w-full">
            {t('submitLogin')}
          </Button>
        </form>

        <div className="mt-6 flex flex-col gap-2 text-sm">
          <Link href="/auth/otp" className="text-[#1d5b54] hover:underline">
            {t('linkToOtp')}
          </Link>
          <Link href="/auth/reset" className="text-[#1d5b54] hover:underline">
            {t('linkToReset')}
          </Link>
          <Link href="/auth/signup" className="text-[#1d5b54] hover:underline">
            {t('linkToSignup')}
          </Link>
        </div>
      </Card>
    </main>
  );
}
