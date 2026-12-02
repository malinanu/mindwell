'use client';

import { useState, type FormEvent } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { Link, useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function SignupPage() {
  const t = useTranslations('Auth');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const router = useRouter();

  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [password, setPassword] = useState('');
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
      setError(t('errorGeneric'));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="mx-auto max-w-md px-4 py-12">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('signupTitle')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('signupSubtitle')}</p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label htmlFor="signup-email" className="block text-sm font-medium text-[#1c2526]">
              {t('emailLabel')}
            </label>
            <input
              id="signup-email"
              type="email"
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526] focus:border-[#1d5b54] focus:outline-none focus:ring-2 focus:ring-[#1d5b54]/30"
            />
          </div>

          <div>
            <label htmlFor="signup-phone" className="block text-sm font-medium text-[#1c2526]">
              {t('phoneLabel')}
            </label>
            <input
              id="signup-phone"
              type="tel"
              autoComplete="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="+94771234567"
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526] focus:border-[#1d5b54] focus:outline-none focus:ring-2 focus:ring-[#1d5b54]/30"
            />
          </div>

          <div>
            <label htmlFor="signup-dob" className="block text-sm font-medium text-[#1c2526]">
              {t('dobYearLabel')}
            </label>
            <input
              id="signup-dob"
              type="number"
              required
              min={1901}
              max={2026}
              value={dobYear}
              onChange={(e) => setDobYear(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526] focus:border-[#1d5b54] focus:outline-none focus:ring-2 focus:ring-[#1d5b54]/30"
            />
          </div>

          <div>
            <label htmlFor="signup-password" className="block text-sm font-medium text-[#1c2526]">
              {t('passwordLabel')}
            </label>
            <input
              id="signup-password"
              type="password"
              required
              minLength={10}
              autoComplete="new-password"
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

          <p className="text-xs text-[#4a5759]">{t('underAgeNotice')}</p>

          <Button type="submit" disabled={submitting} className="w-full">
            {t('submitSignup')}
          </Button>
        </form>

        <div className="mt-6 flex flex-col gap-2 text-sm">
          <Link href="/auth/login" className="text-[#1d5b54] hover:underline">
            {t('linkToLogin')}
          </Link>
        </div>
      </Card>
    </main>
  );
}
