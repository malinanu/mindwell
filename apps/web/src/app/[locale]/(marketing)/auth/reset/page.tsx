'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function ResetPasswordPage() {
  const t = useTranslations('Auth');

  const [identifier, setIdentifier] = useState('');
  const [channel, setChannel] = useState<'email' | 'sms'>('email');
  const [token, setToken] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [status, setStatus] = useState('');
  const [error, setError] = useState('');

  async function handleRequest(e: FormEvent) {
    e.preventDefault();
    setError('');
    setStatus('');
    const { error: apiErr } = await apiClient.POST('/auth/password/reset', {
      body: { identifier: identifier.trim(), channel },
    });
    if (apiErr) {
      setError(t('errorGeneric'));
      return;
    }
    setStatus(t('successResetQueued'));
  }

  async function handleConfirm(e: FormEvent) {
    e.preventDefault();
    setError('');
    setStatus('');
    const { error: apiErr } = await apiClient.POST('/auth/password/reset/confirm', {
      body: { token: token.trim(), new_password: newPassword },
    });
    if (apiErr) {
      setError(t('errorGeneric'));
      return;
    }
    setStatus(t('successResetConfirmed'));
  }

  return (
    <main className="mx-auto max-w-md px-4 py-12">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('resetTitle')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('resetSubtitle')}</p>

        <form onSubmit={handleRequest} className="mt-6 space-y-4">
          <div>
            <label htmlFor="reset-identifier" className="block text-sm font-medium text-[#1c2526]">
              {t('identifierLabel')}
            </label>
            <input
              id="reset-identifier"
              type="text"
              required
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div>
            <label htmlFor="reset-channel" className="block text-sm font-medium text-[#1c2526]">
              {t('channelLabel')}
            </label>
            <select
              id="reset-channel"
              value={channel}
              onChange={(e) => setChannel(e.target.value as 'email' | 'sms')}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            >
              <option value="email">{t('channelEmail')}</option>
              <option value="sms">{t('channelSms')}</option>
            </select>
          </div>

          <Button type="submit" className="w-full">
            {t('requestReset')}
          </Button>
        </form>

        <hr className="my-6 border-[#e2ddd4]" />

        <form onSubmit={handleConfirm} className="space-y-4">
          <div>
            <label htmlFor="reset-token" className="block text-sm font-medium text-[#1c2526]">
              {t('resetTokenLabel')}
            </label>
            <input
              id="reset-token"
              type="text"
              required
              value={token}
              onChange={(e) => setToken(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div>
            <label htmlFor="reset-new-pw" className="block text-sm font-medium text-[#1c2526]">
              {t('newPasswordLabel')}
            </label>
            <input
              id="reset-new-pw"
              type="password"
              required
              minLength={10}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <Button type="submit" variant="outline" className="w-full">
            {t('confirmReset')}
          </Button>
        </form>

        {status && (
          <p role="status" className="mt-4 rounded-md bg-emerald-50 px-3 py-2 text-sm text-emerald-900">
            {status}
          </p>
        )}
        {error && (
          <p role="alert" className="mt-4 rounded-md bg-red-50 px-3 py-2 text-sm text-red-800">
            {error}
          </p>
        )}
      </Card>
    </main>
  );
}
