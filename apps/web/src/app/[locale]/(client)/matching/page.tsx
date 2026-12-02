'use client';

import { useEffect, useState } from 'react';
import { ArrowsLeftRight, CheckCircle, Globe, Sparkle, Users } from '@phosphor-icons/react';
import { useLocale, useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';

type Suggestion = components['schemas']['MatchSuggestion'];

function getApiErrorMessage(err: unknown, fallback: string): string {
  if (err && typeof err === 'object' && 'error' in err) {
    const inner = (err as { error?: { message?: string } }).error;
    if (inner && typeof inner.message === 'string' && inner.message.trim() !== '') {
      return inner.message;
    }
  }
  return fallback;
}

export default function MatchingPage() {
  const t = useTranslations('Care');
  const tPrac = useTranslations('Practitioners');
  const locale = useLocale() as 'en' | 'si' | 'ta';

  const [suggestions, setSuggestions] = useState<Suggestion[]>([]);
  const [loading, setLoading] = useState(true);
  const [chosenId, setChosenId] = useState<string | null>(null);
  const [switchReason, setSwitchReason] = useState('');
  const [statusMessage, setStatusMessage] = useState('');
  const [errorMessage, setErrorMessage] = useState('');
  const [submittingId, setSubmittingId] = useState<string | null>(null);

  useEffect(() => {
    void (async () => {
      setLoading(true);
      try {
        const { data } = await apiClient.GET('/matching/suggestions');
        if (data) {
          setSuggestions(data.suggestions ?? []);
        } else {
          setSuggestions([]);
        }
      } catch {
        setSuggestions([]);
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  function formatReason(reason: string): string {
    if (reason === 'verified_clinical') {
      return t('matchingReasonVerifiedClinical');
    }
    if (reason.startsWith('language:')) {
      return t('matchingReasonLanguage', { value: reason.slice('language:'.length).toUpperCase() });
    }
    if (reason.startsWith('specialty:')) {
      return t('matchingReasonSpecialty', {
        value: reason.slice('specialty:'.length).replace(/_/g, ' '),
      });
    }
    return reason.replace(/_/g, ' ');
  }

  async function choosePractitioner(practitionerId: string) {
    setErrorMessage('');
    setStatusMessage('');
    setSubmittingId(practitionerId);
    try {
      if (chosenId && chosenId !== practitionerId) {
        const { error } = await apiClient.POST('/matching/switch', {
          body: {
            new_practitioner_id: practitionerId,
            reason: switchReason.trim() || 'client_preference',
          },
        });
        if (error) {
          setErrorMessage(getApiErrorMessage(error, t('matchingError')));
          return;
        }
        setChosenId(practitionerId);
        setStatusMessage(t('matchingSwitched'));
      } else {
        const { error } = await apiClient.POST('/matching/choose', {
          body: { practitioner_id: practitionerId },
        });
        if (error) {
          setErrorMessage(getApiErrorMessage(error, t('matchingError')));
          return;
        }
        setChosenId(practitionerId);
        setStatusMessage(t('matchingChosen'));
      }
    } catch {
      setErrorMessage(t('matchingError'));
    } finally {
      setSubmittingId(null);
    }
  }

  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
          {t('matchingTitle')}
        </h1>
        <p className="text-sm text-[#4A5759]">{t('matchingSubtitle')}</p>
      </header>

      {statusMessage && (
        <p
          role="status"
          className="flex items-center gap-2 rounded-xl border border-[#164E47]/20 bg-[#164E47]/8 px-4 py-3 text-sm font-medium text-[#164E47]"
        >
          <CheckCircle className="h-4 w-4 shrink-0" weight="light" aria-hidden="true" />
          <span>{statusMessage}</span>
        </p>
      )}

      {errorMessage && (
        <p
          role="alert"
          className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-4 py-3 text-sm text-[#9E2A2B]"
        >
          {errorMessage}
        </p>
      )}

      {chosenId && suggestions.length > 1 && (
        <div className="max-w-md space-y-1.5">
          <label htmlFor="switch-reason" className="block text-xs font-medium text-[#4A5759]">
            {t('matchingSwitchReasonLabel')}
          </label>
          <Input
            id="switch-reason"
            type="text"
            value={switchReason}
            onChange={(e) => setSwitchReason(e.target.value)}
            placeholder={t('matchingSwitchReasonPlaceholder')}
          />
        </div>
      )}

      {loading ? (
        <div className="grid gap-5 md:grid-cols-3">
          <Skeleton className="h-56 w-full rounded-2xl" />
          <Skeleton className="h-56 w-full rounded-2xl" />
          <Skeleton className="h-56 w-full rounded-2xl" />
        </div>
      ) : suggestions.length === 0 ? (
        <EmptyState
          icon={<Users className="h-6 w-6" weight="light" aria-hidden="true" />}
          title={t('matchingEmpty')}
        />
      ) : (
        <div className="grid gap-5 md:grid-cols-3">
          {suggestions.map((s) => {
            const prac = s.practitioner;
            const isChosen = chosenId === prac.id;
            const bio =
              prac.bio_by_locale?.[locale] ??
              prac.bio_by_locale?.en ??
              Object.values(prac.bio_by_locale ?? {})[0] ??
              '';
            const languages = prac.languages ?? [];
            const specialties = prac.specialties ?? [];
            const reasons = s.reasons ?? [];

            return (
              <Card
                key={prac.id}
                variant="elevated"
                className="flex flex-col justify-between space-y-4"
              >
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <h2 className="text-lg font-semibold text-[#1C2526]">
                        {prac.display_name}
                      </h2>
                      <p className="text-xs uppercase tracking-wider text-[#4A5759]">
                        {prac.category.replace(/_/g, ' ')} · {prac.tier}
                        {prac.years_experience > 0
                          ? ` · ${t('matchingExperience', { years: prac.years_experience })}`
                          : ''}
                      </p>
                    </div>
                    <Badge variant={prac.is_clinical ? 'clinical' : 'nonClinical'}>
                      {prac.is_clinical
                        ? tPrac('clinicalBadge')
                        : tPrac('nonClinicalBadge')}
                    </Badge>
                  </div>

                  {bio ? (
                    <p className="text-sm leading-relaxed text-[#4A5759]">{bio}</p>
                  ) : null}

                  {reasons.length > 0 && (
                    <div className="space-y-1.5">
                      <p className="text-[11px] font-semibold uppercase tracking-wider text-[#4A5759]">
                        {t('matchingReasonsLabel')}
                      </p>
                      <ul className="flex flex-wrap gap-1.5">
                        {reasons.map((r) => (
                          <li
                            key={r}
                            className="inline-flex items-center gap-1 rounded-full bg-[#164E47]/10 px-2.5 py-0.5 text-xs font-medium text-[#164E47]"
                          >
                            <Sparkle className="h-3 w-3 shrink-0" weight="light" aria-hidden="true" />
                            <span>{formatReason(r)}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}

                  {languages.length > 0 && (
                    <div className="flex flex-wrap items-center gap-1.5 text-xs text-[#4A5759]">
                      <Globe className="h-3.5 w-3.5 shrink-0 text-[#164E47]" weight="light" aria-hidden="true" />
                      <span className="font-medium text-[#1C2526]">
                        {t('matchingLanguagesLabel')}:
                      </span>
                      <span>{languages.map((l) => l.toUpperCase()).join(', ')}</span>
                    </div>
                  )}

                  {specialties.length > 0 && (
                    <div className="space-y-1">
                      <p className="text-[11px] font-semibold uppercase tracking-wider text-[#4A5759]">
                        {t('matchingSpecialtiesLabel')}
                      </p>
                      <div className="flex flex-wrap gap-1.5">
                        {specialties.map((sp) => (
                          <span
                            key={sp}
                            className="rounded-full border border-[#E2DDD4] bg-[#FAF9F6] px-2.5 py-0.5 text-xs text-[#1C2526]"
                          >
                            {sp.replace(/_/g, ' ')}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}
                </div>

                <Button
                  className="w-full rounded-full"
                  variant={isChosen ? 'secondary' : 'default'}
                  disabled={submittingId === prac.id || isChosen}
                  onClick={() => choosePractitioner(prac.id)}
                >
                  {chosenId && !isChosen ? (
                    <>
                      <ArrowsLeftRight className="h-4 w-4" weight="light" aria-hidden="true" />
                      <span>{t('matchingSwitchBtn')}</span>
                    </>
                  ) : (
                    <span>{t('matchingChoose')}</span>
                  )}
                </Button>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
