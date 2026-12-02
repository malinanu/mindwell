import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import { HeroSelector } from '../marketing/hero-selector';
import { ConversationalIntakeWizard } from '../onboarding/conversational-intake-wizard';
import MatchingPage from '../../app/[locale]/(client)/matching/page';
import { apiClient } from '@/lib/api/client';

const pushMock = vi.fn();

vi.mock('@/i18n/routing', () => ({
  Link: ({ children, href }: { children: React.ReactNode; href: string }) => (
    <a href={href}>{children}</a>
  ),
  usePathname: () => '/get-started',
  useRouter: () => ({ push: pushMock, replace: vi.fn() }),
}));

vi.mock('@/lib/api/client', () => ({
  apiClient: {
    GET: vi.fn(),
    POST: vi.fn(),
  },
}));

const SAMPLE_QUESTIONS = [
  {
    id: 'care_path',
    kind: 'choice',
    prompt: 'What kind of support are you looking for?',
    options: ['individual', 'couples', 'young_adult'],
  },
  {
    id: 'self_harm',
    kind: 'choice',
    prompt: 'In the last 2 weeks, have you had thoughts of harming yourself?',
    options: ['never', 'sometimes', 'often', 'immediate_risk'],
  },
];

const SAMPLE_CONSENTS = [
  { id: 'doc-terms', kind: 'terms', version: 1, locale: 'en', title: 'Terms (v1)', body_md: 'Terms body', effective_at: '2026-01-01T00:00:00Z' },
  { id: 'doc-privacy', kind: 'privacy', version: 1, locale: 'en', title: 'Privacy (v1)', body_md: 'Privacy body', effective_at: '2026-01-01T00:00:00Z' },
  { id: 'doc-telehealth', kind: 'telehealth', version: 1, locale: 'en', title: 'Telehealth (v1)', body_md: 'Telehealth body', effective_at: '2026-01-01T00:00:00Z' },
  { id: 'doc-emergency', kind: 'emergency_notice', version: 1, locale: 'en', title: 'Emergency (v1)', body_md: 'Emergency body', effective_at: '2026-01-01T00:00:00Z' },
];

describe('Conversational Onboarding Wizard & Matching Upgrade', () => {
  beforeEach(() => {
    window.sessionStorage.clear();
    pushMock.mockReset();
    vi.mocked(apiClient.GET).mockReset();
    vi.mocked(apiClient.POST).mockReset();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('HeroSelector routes individual, couples, and young_adult to /get-started?path=...', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <HeroSelector />
      </NextIntlClientProvider>,
    );

    const individualCta = screen.getByRole('link', { name: enMessages.Marketing.ctaPrimary });
    expect(individualCta).toHaveAttribute('href', '/get-started?path=individual');

    fireEvent.click(screen.getByRole('radio', { name: /Couples & Family/i }));
    expect(screen.getByRole('link', { name: enMessages.Marketing.ctaPrimary })).toHaveAttribute(
      'href',
      '/get-started?path=couples',
    );

    fireEvent.click(screen.getByRole('radio', { name: /Young Adult/i }));
    expect(screen.getByRole('link', { name: enMessages.Marketing.ctaPrimary })).toHaveAttribute(
      'href',
      '/get-started?path=young-adult',
    );
  });

  it('auto-advances on single-select, reveals Sri Lanka crisis card on high risk, and completes atomic signup -> consent -> intake -> /matching', async () => {
    vi.mocked(apiClient.GET).mockImplementation(async (path: string) => {
      if (path === '/intake/form') {
        return { data: { version: 1, locale: 'en', questions: SAMPLE_QUESTIONS } } as never;
      }
      if (path === '/consents/documents') {
        return { data: { documents: SAMPLE_CONSENTS } } as never;
      }
      if (path === '/help/resources') {
        return {
          data: {
            locale: 'en',
            not_emergency_notice: 'Not an emergency service.',
            lines: [
              { number: '1333', label: 'CCCline', description: '24/7' },
              { number: '1926', label: 'NIMH', description: 'Phone & SMS' },
            ],
          },
        } as never;
      }
      return { data: {} } as never;
    });

    vi.mocked(apiClient.POST).mockResolvedValue({ data: { user: { id: 'u1' } } } as never);

    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <ConversationalIntakeWizard
          mode="get-started"
          initialPath="young-adult"
          onComplete={() => pushMock('/matching')}
        />
      </NextIntlClientProvider>,
    );

    // Wait for schema load and verify initialPath pre-filled young_adult
    const youngAdultRadio = await screen.findByRole('radio', { name: /Young Adult/i });
    expect(youngAdultRadio).toHaveAttribute('aria-checked', 'true');

    // Click Individual and verify ~220ms auto-advance to self_harm question
    vi.useFakeTimers();
    fireEvent.click(screen.getByRole('radio', { name: /Individual/i }));
    await act(async () => {
      vi.advanceTimersByTime(250);
    });
    vi.useRealTimers();

    expect(
      await screen.findByText(
        'In the last 2 weeks, have you had thoughts of harming yourself?',
        {},
        { timeout: 4000 },
      ),
    ).toBeInTheDocument();

    // Select immediate_risk -> reveals non-blocking crisis card and stays on step
    fireEvent.click(screen.getByRole('radio', { name: /Right now \/ urgent/i }));
    expect(
      await screen.findByRole('region', { name: enMessages.Onboarding.crisisCard.title }),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /1333/ })).toHaveAttribute('href', 'tel:1333');

    // Continue to Stage 4 account & consents
    fireEvent.click(screen.getByRole('button', { name: enMessages.Onboarding.continue }));
    expect(
      await screen.findByRole(
        'heading',
        { name: enMessages.Onboarding.account.heading },
        { timeout: 4000 },
      ),
    ).toBeInTheDocument();

    // Checkboxes start unchecked
    const checkboxes = screen.getAllByRole('checkbox');
    expect(checkboxes).toHaveLength(4);
    checkboxes.forEach((cb) => expect(cb).not.toBeChecked());

    // Fill account details
    fireEvent.change(screen.getByLabelText(enMessages.Auth.emailLabel), {
      target: { value: 'kasun@example.lk' },
    });
    fireEvent.change(screen.getByLabelText(enMessages.Auth.dobYearLabel), {
      target: { value: '1996' },
    });
    fireEvent.change(screen.getByLabelText(enMessages.Auth.passwordLabel), {
      target: { value: 'StrongPass123!' },
    });

    // Submitting without consents shows error
    fireEvent.click(
      screen.getByRole('button', { name: enMessages.Onboarding.account.submitAndMatch }),
    );
    expect(await screen.findByRole('alert')).toHaveTextContent(
      enMessages.Onboarding.account.consentMissingError,
    );

    // Check all consents and submit
    checkboxes.forEach((cb) => fireEvent.click(cb));
    fireEvent.click(
      screen.getByRole('button', { name: enMessages.Onboarding.account.submitAndMatch }),
    );

    await waitFor(() => {
      expect(apiClient.POST).toHaveBeenCalledTimes(3);
    });
    expect(vi.mocked(apiClient.POST).mock.calls[0]?.[0]).toBe('/auth/signup');
    expect(vi.mocked(apiClient.POST).mock.calls[1]?.[0]).toBe('/consents');
    expect(vi.mocked(apiClient.POST).mock.calls[2]?.[0]).toBe('/intake/responses');
    expect(pushMock).toHaveBeenCalledWith('/matching');
  });

  it('MatchingPage displays reasons, languages, specialties, locale-aware bio, and supports switching', async () => {
    vi.mocked(apiClient.GET).mockResolvedValue({
      data: {
        suggestions: [
          {
            score: 85,
            reasons: ['verified_clinical', 'language:si', 'specialty:anxiety'],
            practitioner: {
              id: 'p1',
              display_name: 'Dr. Nimali Silva',
              category: 'clinical_psychologist',
              is_clinical: true,
              tier: 'senior',
              years_experience: 10,
              status: 'active',
              languages: ['si', 'en'],
              specialties: ['anxiety', 'stress'],
              modalities: ['video'],
              bio_by_locale: {
                en: 'English bio',
                si: 'සිංහල ජීව දත්ත',
              },
              capacity: 15,
            },
          },
          {
            score: 70,
            reasons: ['verified_clinical'],
            practitioner: {
              id: 'p2',
              display_name: 'Dr. Arjuna Perera',
              category: 'psychiatrist',
              is_clinical: true,
              tier: 'consultant',
              years_experience: 14,
              status: 'active',
              languages: ['en'],
              specialties: ['depression'],
              modalities: ['video'],
              bio_by_locale: {
                en: 'Second bio',
                si: 'දෙවන ජීව දත්ත',
              },
              capacity: 10,
            },
          },
        ],
      },
    } as never);
    vi.mocked(apiClient.POST).mockResolvedValue({ data: { id: 'assign-1' } } as never);

    render(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <MatchingPage />
      </NextIntlClientProvider>,
    );

    expect(await screen.findByText('සිංහල ජීව දත්ත')).toBeInTheDocument();
    expect(
      screen.getAllByText(siMessages.Care.matchingReasonVerifiedClinical).length,
    ).toBeGreaterThan(0);
    expect(screen.getByText(/SI, EN/)).toBeInTheDocument();
    expect(screen.getByText('anxiety')).toBeInTheDocument();

    // Choose first practitioner
    const chooseBtns = screen.getAllByRole('button', { name: siMessages.Care.matchingChoose });
    fireEvent.click(chooseBtns[0]);
    expect(await screen.findByRole('status')).toHaveTextContent(siMessages.Care.matchingChosen);

    // Switch to second practitioner
    const switchBtn = await screen.findByRole('button', { name: siMessages.Care.matchingSwitchBtn });
    fireEvent.click(switchBtn);
    await waitFor(() => {
      expect(apiClient.POST).toHaveBeenLastCalledWith('/matching/switch', {
        body: { new_practitioner_id: 'p2', reason: 'client_preference' },
      });
    });
  });

  it('overrides stale sessionStorage care_path when initialPath is provided and resumes partial Stage 4 failure without re-calling signup', async () => {
    window.sessionStorage.setItem(
      'mw_onboarding_draft_v1',
      JSON.stringify({ care_path: 'individual' }),
    );

    vi.mocked(apiClient.GET).mockImplementation(async (path: string) => {
      if (path === '/intake/form') {
        return {
          data: { version: 1, locale: 'en', questions: [SAMPLE_QUESTIONS[0]] },
        } as never;
      }
      if (path === '/consents/documents') {
        return { data: { documents: SAMPLE_CONSENTS } } as never;
      }
      return { data: {} } as never;
    });

    vi.mocked(apiClient.POST)
      .mockResolvedValueOnce({ data: { user: { id: 'u1' } } } as never) // signup succeeds
      .mockResolvedValueOnce({ error: { error: { message: 'Temporary consent error' } } } as never) // consents fails once
      .mockResolvedValueOnce({ data: { complete: true } } as never) // retry consents succeeds
      .mockResolvedValueOnce({ data: { id: 'intake-1' } } as never); // intake succeeds

    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <ConversationalIntakeWizard
          mode="get-started"
          initialPath="couples"
          onComplete={() => pushMock('/matching')}
        />
      </NextIntlClientProvider>,
    );

    const couplesRadio = await screen.findByRole('radio', { name: /Couples & Family/i });
    expect(couplesRadio).toHaveAttribute('aria-checked', 'true');

    fireEvent.click(screen.getByRole('button', { name: enMessages.Onboarding.continue }));
    expect(
      await screen.findByRole(
        'heading',
        { name: enMessages.Onboarding.account.heading },
        { timeout: 4000 },
      ),
    ).toBeInTheDocument();

    screen.getAllByRole('checkbox').forEach((cb) => fireEvent.click(cb));
    fireEvent.change(screen.getByLabelText(enMessages.Auth.emailLabel), {
      target: { value: 'nadeesha@example.lk' },
    });
    fireEvent.change(screen.getByLabelText(enMessages.Auth.dobYearLabel), {
      target: { value: '1994' },
    });
    fireEvent.change(screen.getByLabelText(enMessages.Auth.passwordLabel), {
      target: { value: 'StrongPass123!' },
    });

    // First submit fails at /consents
    fireEvent.click(
      screen.getByRole('button', { name: enMessages.Onboarding.account.submitAndMatch }),
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('Temporary consent error');

    // Retry submit should skip /auth/signup and complete /consents -> /intake/responses
    fireEvent.click(
      screen.getByRole('button', { name: enMessages.Onboarding.account.submitAndMatch }),
    );
    await waitFor(() => {
      expect(pushMock).toHaveBeenCalledWith('/matching');
    });

    const postPaths = vi.mocked(apiClient.POST).mock.calls.map((c) => c[0]);
    expect(postPaths).toEqual(['/auth/signup', '/consents', '/consents', '/intake/responses']);
  });
});
