'use client';

import { useState, type FormEvent } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { Link, useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { AuthSplitShell } from '@/components/auth-split-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

export default function SignupPage() {
  const t = useTranslations('Auth');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const router = useRouter();

  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [dobYear, setDobYear] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setSubmitting(true);
    try {
      const { data, error: apiErr } = await apiClient.POST('/auth/signup', {
        body: {
          email: email.trim() || null,
          phone: phone.trim() || null,
          password,
          dob_year: Number(dobYear),
          locale,
        },
      });
      if (apiErr || !data) {
        setError(apiErr?.error?.message ?? t('errorGeneric'));
        return;
      }
      router.push('/dashboard');
    } catch {
      setError(t('errorServiceUnavailable'));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthSplitShell>
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('signupTitle')}</h1>
      <p className="mt-1.5 text-sm text-[#4A5759]">{t('signupSubtitle')}</p>

      <form onSubmit={handleSubmit} className="mt-6 space-y-4">
        <div className="space-y-1.5">
          <label htmlFor="signup-email" className="block text-sm font-medium text-[#1C2526]">
            {t('emailLabel')}
          </label>
          <Input
            id="signup-email"
            type="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-1.5">
            <label htmlFor="signup-phone" className="block text-sm font-medium text-[#1C2526]">
              {t('phoneLabel')}
            </label>
            <Input
              id="signup-phone"
              type="tel"
              autoComplete="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="+94771234567"
            />
          </div>

          <div className="space-y-1.5">
            <label htmlFor="signup-dob" className="block text-sm font-medium text-[#1C2526]">
              {t('dobYearLabel')}
            </label>
            <Input
              id="signup-dob"
              type="number"
              required
              min={1901}
              max={2026}
              value={dobYear}
              onChange={(e) => setDobYear(e.target.value)}
              className="tabular-nums"
            />
          </div>
        </div>

        <div className="space-y-1.5">
          <label htmlFor="signup-password" className="block text-sm font-medium text-[#1C2526]">
            {t('passwordLabel')}
          </label>
          <div className="relative">
            <Input
              id="signup-password"
              type={showPassword ? 'text' : 'password'}
              required
              minLength={10}
              autoComplete="new-password"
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
          <p className="text-xs text-[#4A5759]">{t('passwordHint')}</p>
        </div>

        {error && (
          <p role="alert" className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]">
            {error}
          </p>
        )}

        <p className="rounded-xl border border-[#E2DDD4] bg-[#F1EFEA]/70 px-3.5 py-2.5 text-xs leading-relaxed text-[#4A5759]">
          {t('underAgeNotice')}
        </p>

        <Button type="submit" disabled={submitting} className="w-full rounded-full">
          {t('submitSignup')}
        </Button>
      </form>

      <div className="mt-6 flex flex-col gap-2 border-t border-[#E2DDD4] pt-5 text-sm">
        <Link href="/auth/login" className="font-medium text-[#164E47] hover:underline">
          {t('linkToLogin')}
        </Link>
      </div>
    </AuthSplitShell>
  );
}
