'use client';

import { useState, type FormEvent } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link, useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { AuthSplitShell } from '@/components/auth-split-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

export default function LoginPage() {
  const t = useTranslations('Auth');
  const router = useRouter();

  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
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
      setError(t('errorServiceUnavailable'));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthSplitShell>
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('loginTitle')}</h1>
      <p className="mt-1.5 text-sm text-[#4A5759]">{t('loginSubtitle')}</p>

      <form onSubmit={handleSubmit} className="mt-6 space-y-4">
        <div className="space-y-1.5">
          <label htmlFor="login-identifier" className="block text-sm font-medium text-[#1C2526]">
            {t('identifierLabel')}
          </label>
          <Input
            id="login-identifier"
            type="text"
            required
            autoComplete="username"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
          />
        </div>

        <div className="space-y-1.5">
          <label htmlFor="login-password" className="block text-sm font-medium text-[#1C2526]">
            {t('passwordLabel')}
          </label>
          <div className="relative">
            <Input
              id="login-password"
              type={showPassword ? 'text' : 'password'}
              required
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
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

        {error && (
          <p role="alert" className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]">
            {error}
          </p>
        )}

        <Button type="submit" disabled={submitting} className="w-full rounded-full">
          {t('submitLogin')}
        </Button>
      </form>

      <div className="mt-6 flex flex-col gap-2.5 border-t border-[#E2DDD4] pt-5 text-sm">
        <Link href="/auth/otp" className="font-medium text-[#164E47] hover:underline">
          {t('linkToOtp')}
        </Link>
        <Link href="/auth/reset" className="text-[#4A5759] hover:text-[#164E47] hover:underline">
          {t('linkToReset')}
        </Link>
        <Link href="/auth/signup" className="font-medium text-[#164E47] hover:underline">
          {t('linkToSignup')}
        </Link>
      </div>
    </AuthSplitShell>
  );
}
