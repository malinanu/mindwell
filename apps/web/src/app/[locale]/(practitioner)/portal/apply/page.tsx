'use client';

import { useState, type FormEvent } from 'react';
import { CheckCircle2 } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';

type Category = components['schemas']['PractitionerApplyRequest']['category'];
type Tier = components['schemas']['PractitionerApplyRequest']['tier'];

export default function PractitionerApplyPage() {
  const t = useTranslations('Practitioners');
  const [displayName, setDisplayName] = useState('');
  const [category, setCategory] = useState<Category>('counsellor');
  const [tier, setTier] = useState<Tier>('associate');
  const [years, setYears] = useState('3');
  const [languages, setLanguages] = useState('en, si');
  const [specialties, setSpecialties] = useState('anxiety, stress');
  const [modalities, setModalities] = useState('text, video');
  const [bioEn, setBioEn] = useState('');
  const [submitted, setSubmitted] = useState(false);

  const isClinical =
    category === 'psychiatrist' ||
    category === 'clinical_psychologist' ||
    category === 'counsellor' ||
    category === 'social_worker';

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setSubmitted(false);
    const { data } = await apiClient.POST('/practitioner/apply', {
      body: {
        display_name: displayName.trim(),
        category,
        is_clinical: isClinical,
        tier,
        years_experience: Number(years) || 0,
        languages: languages.split(',').map((s) => s.trim()).filter(Boolean),
        specialties: specialties.split(',').map((s) => s.trim()).filter(Boolean),
        modalities: modalities.split(',').map((s) => s.trim()).filter(Boolean),
        bio_by_locale: { en: bioEn.trim() },
      },
    });
    if (data) {
      setSubmitted(true);
    }
  }

  return (
    <div className="mx-auto max-w-2xl">
      <Card variant="elevated" className="p-6 sm:p-8">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="space-y-1">
            <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
              {t('applyTitle')}
            </h1>
            <p className="text-sm text-[#4A5759]">{t('applySubtitle')}</p>
          </div>
          <Badge variant={isClinical ? 'clinical' : 'nonClinical'}>
            {isClinical ? t('clinicalBadge') : t('nonClinicalBadge')}
          </Badge>
        </div>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div className="space-y-1.5">
            <label htmlFor="prac-name" className="block text-sm font-medium text-[#1C2526]">
              {t('displayNameLabel')}
            </label>
            <Input
              id="prac-name"
              required
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <label htmlFor="prac-cat" className="block text-sm font-medium text-[#1C2526]">
                {t('categoryLabel')}
              </label>
              <Select
                id="prac-cat"
                value={category}
                onChange={(e) => setCategory(e.target.value as Category)}
              >
                <option value="clinical_psychologist">clinical_psychologist</option>
                <option value="psychiatrist">psychiatrist</option>
                <option value="counsellor">counsellor</option>
                <option value="social_worker">social_worker</option>
                <option value="life_coach">life_coach</option>
                <option value="mentor">mentor</option>
                <option value="religious_counsellor">religious_counsellor</option>
              </Select>
            </div>
            <div className="space-y-1.5">
              <label htmlFor="prac-tier" className="block text-sm font-medium text-[#1C2526]">
                {t('tierLabel')}
              </label>
              <Select
                id="prac-tier"
                value={tier}
                onChange={(e) => setTier(e.target.value as Tier)}
              >
                <option value="associate">associate</option>
                <option value="senior">senior</option>
                <option value="consultant">consultant</option>
              </Select>
            </div>
          </div>

          <div className="space-y-1.5">
            <label htmlFor="prac-years" className="block text-sm font-medium text-[#1C2526]">
              {t('yearsLabel')}
            </label>
            <Input
              id="prac-years"
              type="number"
              min={0}
              value={years}
              onChange={(e) => setYears(e.target.value)}
              className="tabular-nums"
            />
          </div>

          <div className="space-y-1.5">
            <label htmlFor="prac-langs" className="block text-sm font-medium text-[#1C2526]">
              {t('languagesLabel')}
            </label>
            <Input
              id="prac-langs"
              value={languages}
              onChange={(e) => setLanguages(e.target.value)}
            />
          </div>

          <div className="space-y-1.5">
            <label htmlFor="prac-specs" className="block text-sm font-medium text-[#1C2526]">
              {t('specialtiesLabel')}
            </label>
            <Input
              id="prac-specs"
              value={specialties}
              onChange={(e) => setSpecialties(e.target.value)}
            />
          </div>

          <div className="space-y-1.5">
            <label htmlFor="prac-mods" className="block text-sm font-medium text-[#1C2526]">
              {t('modalitiesLabel')}
            </label>
            <Input
              id="prac-mods"
              value={modalities}
              onChange={(e) => setModalities(e.target.value)}
            />
          </div>

          <div className="space-y-1.5">
            <label htmlFor="prac-bio" className="block text-sm font-medium text-[#1C2526]">
              {t('bioEnLabel')}
            </label>
            <Textarea
              id="prac-bio"
              rows={3}
              value={bioEn}
              onChange={(e) => setBioEn(e.target.value)}
            />
          </div>

          {submitted && (
            <p role="status" className="flex items-center gap-2 text-sm font-medium text-[#164E47]">
              <CheckCircle2 className="h-4 w-4 shrink-0" strokeWidth={1.5} aria-hidden="true" />
              <span>{t('applicationSubmitted')}</span>
            </p>
          )}

          <Button type="submit" className="rounded-full">
            {t('submitApplication')}
          </Button>
        </form>
      </Card>
    </div>
  );
}
