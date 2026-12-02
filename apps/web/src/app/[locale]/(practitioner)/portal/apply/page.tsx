'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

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
    <main className="mx-auto max-w-2xl px-4 py-10">
      <Card className="border-[#e2ddd4] bg-white p-6">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('applyTitle')}</h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('applySubtitle')}</p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label htmlFor="prac-name" className="block text-sm font-medium text-[#1c2526]">
              {t('displayNameLabel')}
            </label>
            <input
              id="prac-name"
              required
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <label htmlFor="prac-cat" className="block text-sm font-medium text-[#1c2526]">
                {t('categoryLabel')}
              </label>
              <select
                id="prac-cat"
                value={category}
                onChange={(e) => setCategory(e.target.value as Category)}
                className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
              >
                <option value="clinical_psychologist">clinical_psychologist</option>
                <option value="psychiatrist">psychiatrist</option>
                <option value="counsellor">counsellor</option>
                <option value="social_worker">social_worker</option>
                <option value="life_coach">life_coach</option>
                <option value="mentor">mentor</option>
                <option value="religious_counsellor">religious_counsellor</option>
              </select>
            </div>
            <div>
              <label htmlFor="prac-tier" className="block text-sm font-medium text-[#1c2526]">
                {t('tierLabel')}
              </label>
              <select
                id="prac-tier"
                value={tier}
                onChange={(e) => setTier(e.target.value as Tier)}
                className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
              >
                <option value="associate">associate</option>
                <option value="senior">senior</option>
                <option value="consultant">consultant</option>
              </select>
            </div>
          </div>

          <div>
            <label htmlFor="prac-years" className="block text-sm font-medium text-[#1c2526]">
              {t('yearsLabel')}
            </label>
            <input
              id="prac-years"
              type="number"
              min={0}
              value={years}
              onChange={(e) => setYears(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div>
            <label htmlFor="prac-langs" className="block text-sm font-medium text-[#1c2526]">
              {t('languagesLabel')}
            </label>
            <input
              id="prac-langs"
              value={languages}
              onChange={(e) => setLanguages(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div>
            <label htmlFor="prac-specs" className="block text-sm font-medium text-[#1c2526]">
              {t('specialtiesLabel')}
            </label>
            <input
              id="prac-specs"
              value={specialties}
              onChange={(e) => setSpecialties(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div>
            <label htmlFor="prac-mods" className="block text-sm font-medium text-[#1c2526]">
              {t('modalitiesLabel')}
            </label>
            <input
              id="prac-mods"
              value={modalities}
              onChange={(e) => setModalities(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          <div>
            <label htmlFor="prac-bio" className="block text-sm font-medium text-[#1c2526]">
              {t('bioEnLabel')}
            </label>
            <textarea
              id="prac-bio"
              rows={3}
              value={bioEn}
              onChange={(e) => setBioEn(e.target.value)}
              className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>

          {submitted && (
            <p role="status" className="text-sm font-medium text-[#1d5b54]">
              {t('applicationSubmitted')}
            </p>
          )}

          <Button type="submit">{t('submitApplication')}</Button>
        </form>
      </Card>
    </main>
  );
}
