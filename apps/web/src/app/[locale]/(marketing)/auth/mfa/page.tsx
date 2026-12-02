'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

export default function MfaPage() {
  const t = useTranslations('Auth');
  const router = useRouter();

  const [code, setCode] = useState('');
  const [enrollUri, setEnrollUri] = useState('');
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [error, setError] = useState('');

  async function handleVerify(e: FormEvent) {
    e.preventDefault();
    setError('');
    const { data, error: apiErr } = await apiClient.POST('/auth/mfa/totp/verify', {
      body: { code: code.trim() },
    });
    if (apiErr || !data) {
      setError(apiErr?.error?.message ?? t('errorGeneric'));
      return;
    }
    router.push(data.user.active_role === 'client' ? '/dashboard' : '/console');
  }

  async function handleEnroll() {
    setError('');
    const { data, error: apiErr } = await apiClient.POST('/auth/mfa/totp/enroll');
    if (apiErr || !data) {
      setError(apiErr?.error?.message ?? t('errorGeneric'));
      return;
    }
    setEnrollUri(data.otpauth_uri);
    setRecoveryCodes(data.recovery_codes);
  }

  return (
    <main className="mx-auto max-w-md px-4 py-12">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('mfaTitle')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('mfaSubtitle')}</p>

        <form onSubmit={handleVerify} className="mt-6 space-y-4">
          <div>
            <label htmlFor="mfa-code" className="block text-sm font-medium text-[#1c2526]">
              {t('totpCodeLabel')}
            </label>
            <input
              id="mfa-code"
              type="text"
              required
              autoComplete="one-time-code"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          {error && (
            <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-800">
              {error}
            </p>
          )}

          <Button type="submit" className="w-full">
            {t('verifyMfa')}
          </Button>
        </form>

        <div className="mt-4">
          <Button type="button" variant="outline" onClick={handleEnroll} className="w-full">
            {t('enrollMfa')}
          </Button>
        </div>

        {enrollUri && (
          <div className="mt-4 space-y-2 rounded-lg border border-[#e2ddd4] bg-[#faf8f5] p-3 text-xs">
            <p className="break-all font-mono text-[#1c2526]">{enrollUri}</p>
            <ul className="grid grid-cols-2 gap-1 font-mono text-[#4a5759]">
              {recoveryCodes.map((c) => (
                <li key={c}>{c}</li>
              ))}
            </ul>
          </div>
        )}
      </Card>
    </main>
  );
}
