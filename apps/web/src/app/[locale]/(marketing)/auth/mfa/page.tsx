'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import { AuthSplitShell } from '@/components/auth-split-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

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
    try {
      const { data, error: apiErr } = await apiClient.POST('/auth/mfa/totp/enroll');
      if (apiErr || !data) {
        setError(apiErr?.error?.message ?? t('errorGeneric'));
        return;
      }
      setEnrollUri(data.otpauth_uri);
      setRecoveryCodes(data.recovery_codes);
    } catch {
      setError(t('errorServiceUnavailable'));
    }
  }

  return (
    <AuthSplitShell>
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('mfaTitle')}</h1>
      <p className="mt-1.5 text-sm text-[#4A5759]">{t('mfaSubtitle')}</p>

      <form onSubmit={handleVerify} className="mt-6 space-y-4">
        <div className="space-y-1.5">
          <label htmlFor="mfa-code" className="block text-sm font-medium text-[#1C2526]">
            {t('totpCodeLabel')}
          </label>
          <Input
            id="mfa-code"
            type="text"
            required
            autoComplete="one-time-code"
            value={code}
            onChange={(e) => setCode(e.target.value)}
            className="font-mono tabular-nums tracking-widest"
          />
        </div>

        {error && (
          <p role="alert" className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]">
            {error}
          </p>
        )}

        <Button type="submit" className="w-full rounded-full">
          {t('verifyMfa')}
        </Button>
      </form>

      <div className="mt-3">
        <Button type="button" variant="outline" onClick={handleEnroll} className="w-full rounded-full">
          {t('enrollMfa')}
        </Button>
      </div>

      {enrollUri && (
        <div className="mt-5 space-y-2.5 rounded-xl border border-[#E2DDD4] bg-[#F1EFEA] p-4 text-xs">
          <p className="break-all font-mono text-[#1C2526]">{enrollUri}</p>
          <ul className="grid grid-cols-2 gap-1.5 font-mono text-[#4A5759] tabular-nums">
            {recoveryCodes.map((c) => (
              <li key={c}>{c}</li>
            ))}
          </ul>
        </div>
      )}
    </AuthSplitShell>
  );
}
