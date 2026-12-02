'use client';

import { useState, type FormEvent } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { AuthSplitShell } from '@/components/auth-split-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';

export default function ResetPasswordPage() {
  const t = useTranslations('Auth');

  const [identifier, setIdentifier] = useState('');
  const [channel, setChannel] = useState<'email' | 'sms'>('email');
  const [token, setToken] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [status, setStatus] = useState('');
  const [error, setError] = useState('');

  async function handleRequest(e: FormEvent) {
    e.preventDefault();
    setError('');
    setStatus('');
    try {
      const { error: apiErr } = await apiClient.POST('/auth/password/reset', {
        body: { identifier: identifier.trim(), channel },
      });
      if (apiErr) {
        setError(t('errorGeneric'));
        return;
      }
      setStatus(t('successResetQueued'));
    } catch {
      setError(t('errorServiceUnavailable'));
    }
  }

  async function handleConfirm(e: FormEvent) {
    e.preventDefault();
    setError('');
    setStatus('');
    try {
      const { error: apiErr } = await apiClient.POST('/auth/password/reset/confirm', {
        body: { token: token.trim(), new_password: newPassword },
      });
      if (apiErr) {
        setError(t('errorGeneric'));
        return;
      }
      setStatus(t('successResetConfirmed'));
    } catch {
      setError(t('errorServiceUnavailable'));
    }
  }

  return (
    <AuthSplitShell>
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('resetTitle')}</h1>
      <p className="mt-1.5 text-sm text-[#4A5759]">{t('resetSubtitle')}</p>

      <form onSubmit={handleRequest} className="mt-6 space-y-4">
        <div className="space-y-1.5">
          <label htmlFor="reset-identifier" className="block text-sm font-medium text-[#1C2526]">
            {t('identifierLabel')}
          </label>
          <Input
            id="reset-identifier"
            type="text"
            required
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <label htmlFor="reset-channel" className="block text-sm font-medium text-[#1C2526]">
            {t('channelLabel')}
          </label>
          <Select
            id="reset-channel"
            value={channel}
            onChange={(e) => setChannel(e.target.value as 'email' | 'sms')}
          >
            <option value="email">{t('channelEmail')}</option>
            <option value="sms">{t('channelSms')}</option>
          </Select>
        </div>

        <Button type="submit" className="w-full rounded-full">
          {t('requestReset')}
        </Button>
      </form>

      <hr className="my-6 border-[#E2DDD4]" />

      <form onSubmit={handleConfirm} className="space-y-4">
        <div className="space-y-1.5">
          <label htmlFor="reset-token" className="block text-sm font-medium text-[#1C2526]">
            {t('resetTokenLabel')}
          </label>
          <Input
            id="reset-token"
            type="text"
            required
            value={token}
            onChange={(e) => setToken(e.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <label htmlFor="reset-new-pw" className="block text-sm font-medium text-[#1C2526]">
            {t('newPasswordLabel')}
          </label>
          <div className="relative">
            <Input
              id="reset-new-pw"
              type={showPassword ? 'text' : 'password'}
              required
              minLength={10}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className="pr-11"
            />
            <button
              type="button"
              onClick={() => setShowPassword((p) => !p)}
              aria-label={showPassword ? t('hidePassword') : t('showPassword')}
              className="absolute right-1.5 top-1/2 inline-flex min-h-[36px] min-w-[36px] -translate-y-1/2 items-center justify-center rounded-lg text-[#4A5759] hover:bg-[#F1EFEA] hover:text-[#1C2526] cursor-pointer"
            >
              {showPassword ? (
                <EyeOff className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
              ) : (
                <Eye className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
              )}
            </button>
          </div>
        </div>

        <Button type="submit" variant="outline" className="w-full rounded-full">
          {t('confirmReset')}
        </Button>
      </form>

      {status && (
        <p role="status" className="mt-4 rounded-xl border border-[#164E47]/20 bg-[#164E47]/8 px-3.5 py-2.5 text-sm text-[#164E47]">
          {status}
        </p>
      )}
      {error && (
        <p role="alert" className="mt-4 rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]">
          {error}
        </p>
      )}

      <div className="mt-6 border-t border-[#E2DDD4] pt-5 text-sm">
        <Link href="/auth/login" className="font-medium text-[#164E47] hover:underline">
          {t('linkToLogin')}
        </Link>
      </div>
    </AuthSplitShell>
  );
}
