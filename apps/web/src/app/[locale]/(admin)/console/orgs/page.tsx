'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';

type Utilisation = components['schemas']['OrgUtilisationResponse'];
type OrgProgram = components['schemas']['OrgProgram'];
type TierCap = components['schemas']['CreateOrgProgramRequest']['tier_cap'];
type EligibilityMode = components['schemas']['CreateOrgProgramRequest']['eligibility_mode'];

export default function OrgPortalPage() {
  const t = useTranslations('Orgs');
  const [orgId, setOrgId] = useState('');
  const [report, setReport] = useState<Utilisation | null>(null);

  // Create program state
  const [creditsPerMember, setCreditsPerMember] = useState('4');
  const [tierCap, setTierCap] = useState<TierCap>('senior');
  const [eligibilityMode, setEligibilityMode] = useState<EligibilityMode>('code');
  const [budgetCapCents, setBudgetCapCents] = useState('12000000');
  const [createdProgram, setCreatedProgram] = useState<OrgProgram | null>(null);
  const [programError, setProgramError] = useState('');

  // Generate codes state
  const [programId, setProgramId] = useState('');
  const [codeCount, setCodeCount] = useState('5');
  const [maxUses, setMaxUses] = useState('1');
  const [generatedCodes, setGeneratedCodes] = useState<string[]>([]);
  const [codesError, setCodesError] = useState('');

  async function loadReport() {
    if (!orgId.trim()) return;
    const { data } = await apiClient.GET('/orgs/{id}/utilisation', {
      params: { path: { id: orgId.trim() } },
    });
    if (data) setReport(data);
  }

  async function handleCreateProgram(e: FormEvent) {
    e.preventDefault();
    setProgramError('');
    if (!orgId.trim()) {
      setProgramError(t('orgIdRequired'));
      return;
    }
    const { data, error } = await apiClient.POST('/orgs/{id}/programs', {
      params: { path: { id: orgId.trim() } },
      body: {
        credits_per_member: Number(creditsPerMember) || 1,
        tier_cap: tierCap,
        eligibility_mode: eligibilityMode,
        budget_cap_cents: Number(budgetCapCents) || 0,
      },
    });
    if (error || !data) {
      setProgramError(t('programError'));
      return;
    }
    setCreatedProgram(data);
    setProgramId(data.id);
  }

  async function handleGenerateCodes(e: FormEvent) {
    e.preventDefault();
    setCodesError('');
    if (!programId.trim()) {
      setCodesError(t('programIdRequired'));
      return;
    }
    const { data, error } = await apiClient.POST('/programs/{id}/codes', {
      params: { path: { id: programId.trim() } },
      body: {
        count: Number(codeCount) || 1,
        max_uses: Number(maxUses) || 1,
      },
    });
    if (error || !data) {
      setCodesError(t('codesError'));
      return;
    }
    setGeneratedCodes(data.codes);
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('portalTitle')}</h1>

      <div className="flex flex-wrap gap-2.5">
        <Input
          type="text"
          aria-label={t('orgIdLabel')}
          placeholder={t('orgIdPlaceholder')}
          value={orgId}
          onChange={(e) => setOrgId(e.target.value)}
          className="flex-1 bg-white font-mono"
        />
        <Button onClick={loadReport} className="rounded-full">
          {t('loadReport')}
        </Button>
      </div>

      {report && (
        <Card variant="elevated">
          {report.cohort_suppressed ? (
            <p className="text-sm text-[#4A5759]">{t('cohortSuppressed')}</p>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] p-4">
                <p className="text-xs text-[#4A5759]">{t('enrolledCountLabel')}</p>
                <p className="mt-1 text-2xl font-semibold text-[#1C2526] tabular-nums">
                  {report.enrolled_count}
                </p>
              </div>
              <div className="rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] p-4">
                <p className="text-xs text-[#4A5759]">{t('sessionsUsedLabel')}</p>
                <p className="mt-1 text-2xl font-semibold text-[#164E47] tabular-nums">
                  {report.sessions_used}
                </p>
              </div>
            </div>
          )}
        </Card>
      )}

      <div className="grid gap-6 md:grid-cols-2">
        <Card variant="elevated" className="space-y-4">
          <h2 className="text-base font-semibold text-[#1C2526]">{t('createProgramHeading')}</h2>
          <form onSubmit={handleCreateProgram} className="space-y-3">
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1">
                <label htmlFor="prog-credits" className="block text-xs font-medium text-[#1C2526]">
                  {t('creditsPerMemberLabel')}
                </label>
                <Input
                  id="prog-credits"
                  type="number"
                  min={1}
                  value={creditsPerMember}
                  onChange={(e) => setCreditsPerMember(e.target.value)}
                />
              </div>
              <div className="space-y-1">
                <label htmlFor="prog-budget" className="block text-xs font-medium text-[#1C2526]">
                  {t('budgetCapLabel')}
                </label>
                <Input
                  id="prog-budget"
                  type="number"
                  min={0}
                  value={budgetCapCents}
                  onChange={(e) => setBudgetCapCents(e.target.value)}
                />
              </div>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1">
                <label htmlFor="prog-tier" className="block text-xs font-medium text-[#1C2526]">
                  {t('tierCapLabel')}
                </label>
                <Select
                  id="prog-tier"
                  value={tierCap}
                  onChange={(e) => setTierCap(e.target.value as TierCap)}
                >
                  <option value="associate">associate</option>
                  <option value="senior">senior</option>
                  <option value="consultant">consultant</option>
                </Select>
              </div>
              <div className="space-y-1">
                <label htmlFor="prog-elig" className="block text-xs font-medium text-[#1C2526]">
                  {t('eligibilityModeLabel')}
                </label>
                <Select
                  id="prog-elig"
                  value={eligibilityMode}
                  onChange={(e) => setEligibilityMode(e.target.value as EligibilityMode)}
                >
                  <option value="code">code</option>
                  <option value="email_domain">email_domain</option>
                  <option value="list">list</option>
                  <option value="member_id">member_id</option>
                </Select>
              </div>
            </div>
            {programError && <p className="text-xs text-[#9E2A2B]">{programError}</p>}
            {createdProgram && (
              <p className="text-xs text-[#164E47]">
                {t('programCreated')}: <span className="font-mono">{createdProgram.id}</span>
              </p>
            )}
            <Button type="submit">{t('createProgramAction')}</Button>
          </form>
        </Card>

        <Card variant="elevated" className="space-y-4">
          <h2 className="text-base font-semibold text-[#1C2526]">{t('generateCodesHeading')}</h2>
          <form onSubmit={handleGenerateCodes} className="space-y-3">
            <div className="space-y-1">
              <label htmlFor="code-prog-id" className="block text-xs font-medium text-[#1C2526]">
                {t('programIdLabel')}
              </label>
              <Input
                id="code-prog-id"
                value={programId}
                onChange={(e) => setProgramId(e.target.value)}
                className="font-mono"
              />
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1">
                <label htmlFor="code-count" className="block text-xs font-medium text-[#1C2526]">
                  {t('codeCountLabel')}
                </label>
                <Input
                  id="code-count"
                  type="number"
                  min={1}
                  max={500}
                  value={codeCount}
                  onChange={(e) => setCodeCount(e.target.value)}
                />
              </div>
              <div className="space-y-1">
                <label htmlFor="code-max-uses" className="block text-xs font-medium text-[#1C2526]">
                  {t('maxUsesLabel')}
                </label>
                <Input
                  id="code-max-uses"
                  type="number"
                  min={1}
                  value={maxUses}
                  onChange={(e) => setMaxUses(e.target.value)}
                />
              </div>
            </div>
            {codesError && <p className="text-xs text-[#9E2A2B]">{codesError}</p>}
            <Button type="submit">{t('generateCodesAction')}</Button>
          </form>

          {generatedCodes.length > 0 && (
            <div className="flex flex-wrap gap-1.5 pt-2">
              {generatedCodes.map((c) => (
                <Badge key={c} variant="neutral" className="font-mono">
                  {c}
                </Badge>
              ))}
            </div>
          )}
        </Card>
      </div>
    </div>
  );
}
