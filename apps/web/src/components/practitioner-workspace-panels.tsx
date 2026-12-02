'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';

type Category = components['schemas']['PractitionerApplyRequest']['category'];
type Tier = components['schemas']['PractitionerApplyRequest']['tier'];
type AvailabilityRule = components['schemas']['AvailabilityRuleInput'];

export function PractitionerWorkspacePanels() {
  const t = useTranslations('Practitioners');

  // Profile update
  const [displayName, setDisplayName] = useState('');
  const [category, setCategory] = useState<Category>('counsellor');
  const [tier, setTier] = useState<Tier>('associate');
  const [years, setYears] = useState('3');
  const [languages, setLanguages] = useState('en, si');
  const [specialties, setSpecialties] = useState('anxiety, stress');
  const [modalities, setModalities] = useState('text, video');
  const [bioEn, setBioEn] = useState('');
  const [profileStatus, setProfileStatus] = useState('');

  // Weekly availability
  const [rules, setRules] = useState<AvailabilityRule[]>([
    { weekday: 1, start_min: 540, end_min: 1020, tz: 'Asia/Colombo' },
    { weekday: 3, start_min: 540, end_min: 1020, tz: 'Asia/Colombo' },
  ]);
  const [availStatus, setAvailStatus] = useState('');

  // Credential upload
  const [credType, setCredType] = useState('slmc_registration');
  const [credIssuer, setCredIssuer] = useState('');
  const [credNumber, setCredNumber] = useState('');
  const [credFilename, setCredFilename] = useState('');
  const [credBase64, setCredBase64] = useState('');
  const [credStatus, setCredStatus] = useState('');

  const isClinical =
    category === 'psychiatrist' ||
    category === 'clinical_psychologist' ||
    category === 'counsellor' ||
    category === 'social_worker';

  async function handleUpdateProfile(e: FormEvent) {
    e.preventDefault();
    setProfileStatus('');
    const { data, error } = await apiClient.PUT('/practitioner/profile', {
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
    setProfileStatus(error || !data ? t('profileError') : t('profileSaved'));
  }

  async function handleSaveAvailability(e: FormEvent) {
    e.preventDefault();
    setAvailStatus('');
    const { data, error } = await apiClient.PUT('/practitioner/availability', {
      body: { rules },
    });
    setAvailStatus(error || !data ? t('availabilityError') : t('availabilitySaved'));
  }

  async function handleUploadCredential(e: FormEvent) {
    e.preventDefault();
    setCredStatus('');
    const { data, error } = await apiClient.POST('/practitioner/credentials', {
      body: {
        type: credType.trim(),
        issuer: credIssuer.trim(),
        number: credNumber.trim(),
        filename: credFilename.trim() || 'credential.pdf',
        content_base64: credBase64.trim() || 'JVBERi0xLjQK',
      },
    });
    setCredStatus(error || !data ? t('credentialError') : t('credentialSaved'));
  }

  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Card variant="elevated" className="space-y-4">
        <h2 className="text-base font-semibold text-[#1C2526]">{t('profileHeading')}</h2>
        <form onSubmit={handleUpdateProfile} className="space-y-3">
          <div className="space-y-1">
            <label htmlFor="portal-prof-name" className="block text-xs font-medium text-[#1C2526]">
              {t('displayNameLabel')}
            </label>
            <Input
              id="portal-prof-name"
              required
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
          </div>
          <div className="grid gap-3 sm:grid-cols-3">
            <div className="space-y-1">
              <label htmlFor="portal-prof-cat" className="block text-xs font-medium text-[#1C2526]">
                {t('categoryLabel')}
              </label>
              <Select
                id="portal-prof-cat"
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
            <div className="space-y-1">
              <label htmlFor="portal-prof-tier" className="block text-xs font-medium text-[#1C2526]">
                {t('tierLabel')}
              </label>
              <Select
                id="portal-prof-tier"
                value={tier}
                onChange={(e) => setTier(e.target.value as Tier)}
              >
                <option value="associate">associate</option>
                <option value="senior">senior</option>
                <option value="consultant">consultant</option>
              </Select>
            </div>
            <div className="space-y-1">
              <label htmlFor="portal-prof-yrs" className="block text-xs font-medium text-[#1C2526]">
                {t('yearsLabel')}
              </label>
              <Input
                id="portal-prof-yrs"
                type="number"
                min={0}
                value={years}
                onChange={(e) => setYears(e.target.value)}
              />
            </div>
          </div>
          <div className="grid gap-3 sm:grid-cols-3">
            <Input
              aria-label="Languages"
              value={languages}
              onChange={(e) => setLanguages(e.target.value)}
            />
            <Input
              aria-label="Specialties"
              value={specialties}
              onChange={(e) => setSpecialties(e.target.value)}
            />
            <Input
              aria-label="Modalities"
              value={modalities}
              onChange={(e) => setModalities(e.target.value)}
            />
          </div>
          <Textarea
            aria-label="Bio"
            rows={3}
            value={bioEn}
            onChange={(e) => setBioEn(e.target.value)}
          />
          {profileStatus && <p className="text-xs text-[#164E47]">{profileStatus}</p>}
          <Button type="submit">{t('profileSaveAction')}</Button>
        </form>
      </Card>

      <div className="space-y-6">
        <Card variant="elevated" className="space-y-4">
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-base font-semibold text-[#1C2526]">{t('availabilityHeading')}</h2>
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() =>
                setRules([...rules, { weekday: 5, start_min: 540, end_min: 1020, tz: 'Asia/Colombo' }])
              }
            >
              {t('availabilityAddRule')}
            </Button>
          </div>
          <form onSubmit={handleSaveAvailability} className="space-y-3">
            {rules.map((r, idx) => (
              <div key={idx} className="grid gap-2 sm:grid-cols-4">
                <Select
                  aria-label="Weekday"
                  value={String(r.weekday)}
                  onChange={(e) => {
                    const next = [...rules];
                    next[idx] = { ...r, weekday: Number(e.target.value) };
                    setRules(next);
                  }}
                >
                  <option value="0">Sun</option>
                  <option value="1">Mon</option>
                  <option value="2">Tue</option>
                  <option value="3">Wed</option>
                  <option value="4">Thu</option>
                  <option value="5">Fri</option>
                  <option value="6">Sat</option>
                </Select>
                <Input
                  type="number"
                  aria-label="Start minutes"
                  value={r.start_min}
                  onChange={(e) => {
                    const next = [...rules];
                    next[idx] = { ...r, start_min: Number(e.target.value) };
                    setRules(next);
                  }}
                />
                <Input
                  type="number"
                  aria-label="End minutes"
                  value={r.end_min}
                  onChange={(e) => {
                    const next = [...rules];
                    next[idx] = { ...r, end_min: Number(e.target.value) };
                    setRules(next);
                  }}
                />
                <Input
                  aria-label="Timezone"
                  value={r.tz}
                  onChange={(e) => {
                    const next = [...rules];
                    next[idx] = { ...r, tz: e.target.value };
                    setRules(next);
                  }}
                />
              </div>
            ))}
            {availStatus && <p className="text-xs text-[#164E47]">{availStatus}</p>}
            <Button type="submit">{t('availabilitySaveAction')}</Button>
          </form>
        </Card>

        <Card variant="elevated" className="space-y-4">
          <h2 className="text-base font-semibold text-[#1C2526]">{t('credentialHeading')}</h2>
          <form onSubmit={handleUploadCredential} className="space-y-3">
            <div className="grid gap-3 sm:grid-cols-2">
              <Input
                placeholder={t('credentialTypeLabel')}
                value={credType}
                onChange={(e) => setCredType(e.target.value)}
              />
              <Input
                required
                placeholder={t('credentialIssuerLabel')}
                value={credIssuer}
                onChange={(e) => setCredIssuer(e.target.value)}
              />
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <Input
                required
                placeholder={t('credentialNumberLabel')}
                value={credNumber}
                onChange={(e) => setCredNumber(e.target.value)}
              />
              <Input
                placeholder={t('credentialFilenameLabel')}
                value={credFilename}
                onChange={(e) => setCredFilename(e.target.value)}
              />
            </div>
            <Input
              placeholder={t('credentialBase64Label')}
              value={credBase64}
              onChange={(e) => setCredBase64(e.target.value)}
              className="font-mono text-xs"
            />
            {credStatus && <p className="text-xs text-[#164E47]">{credStatus}</p>}
            <Button type="submit">{t('credentialSaveAction')}</Button>
          </form>
        </Card>
      </div>
    </div>
  );
}
