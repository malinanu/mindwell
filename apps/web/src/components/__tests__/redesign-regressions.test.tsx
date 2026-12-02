import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import taMessages from '../../../messages/ta.json';
import { CrisisBanner } from '../crisis-banner';
import { SiteHeader } from '../site-header';
import { HeroSelector } from '../marketing/hero-selector';
import { TopicsExplorer } from '../marketing/topics-explorer';
import { FaqAccordion } from '../marketing/faq-accordion';
import { apiClient } from '@/lib/api/client';
import ArticlesPage from '../../app/[locale]/(marketing)/articles/page';
import PractitionersDirectoryPage from '../../app/[locale]/(marketing)/practitioners/page';
import ClinicalNotesPage from '../../app/[locale]/(practitioner)/portal/notes/page';
import AdminConsolePage from '../../app/[locale]/(admin)/console/page';

vi.mock('@/i18n/routing', () => ({
  Link: ({ children, href }: { children: React.ReactNode; href: string }) => <a href={href}>{children}</a>,
  usePathname: () => '/console',
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}));

vi.mock('@/lib/api/client', () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({
      data: {
        practitioners: [
          {
            id: 'prac-1',
            display_name: 'Dr. Kavinda Perera',
            category: 'clinical_psychologist',
            is_clinical: true,
            tier: 'senior',
            years_experience: 8,
            languages: ['en', 'si'],
            specialties: ['anxiety'],
            modalities: ['video', 'text'],
            bio_by_locale: {
              en: 'English clinical bio',
              si: 'සිංහල සායනික හැඳින්වීම',
              ta: 'தமிழ் மருத்துவ சுயவிவரம்',
            },
          },
        ],
      },
    }),
    POST: vi.fn().mockResolvedValue({ data: { id: 'note-1' } }),
  },
}));

describe('Redesign Regression & Accessibility Contracts', () => {
  it('CrisisBanner closes on Escape and renders clickable tel: links', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <CrisisBanner />
      </NextIntlClientProvider>,
    );

    fireEvent.click(screen.getByRole('button', { name: enMessages.Common.getHelpNow }));
    expect(screen.getByRole('dialog')).toBeInTheDocument();

    expect(screen.getByRole('link', { name: /1333/ })).toHaveAttribute('href', 'tel:1333');
    expect(screen.getByRole('link', { name: /1926/ })).toHaveAttribute('href', 'tel:1926');
    expect(screen.getByRole('link', { name: /011 269 2909/ })).toHaveAttribute('href', 'tel:0112692909');
    expect(screen.getByRole('link', { name: /1990/ })).toHaveAttribute('href', 'tel:1990');
    expect(screen.getByRole('link', { name: /119/ })).toHaveAttribute('href', 'tel:119');

    // Focus trap: Shift+Tab from first close button wraps to bottom Close button
    const closeButtons = screen.getAllByRole('button', { name: enMessages.Crisis.close });
    closeButtons[0].focus();
    fireEvent.keyDown(window, { key: 'Tab', shiftKey: true });
    expect(document.activeElement).toBe(closeButtons[closeButtons.length - 1]);

    // Tab from bottom Close button wraps back to first close button
    fireEvent.keyDown(window, { key: 'Tab' });
    expect(document.activeElement).toBe(closeButtons[0]);

    fireEvent.keyDown(window, { key: 'Escape' });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('AdminConsolePage renders localized navigation without hardcoded English aria-label', () => {
    render(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <AdminConsolePage />
      </NextIntlClientProvider>,
    );

    const nav = screen.getByRole('navigation', { name: siMessages.Shells.adminTitle });
    expect(nav).toBeInTheDocument();
  });

  it('PractitionersDirectoryPage uses searchAction submit button and locale-aware bio', async () => {
    render(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <PractitionersDirectoryPage />
      </NextIntlClientProvider>,
    );

    expect(
      screen.getByRole('button', { name: siMessages.Practitioners.searchAction }),
    ).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.getByText('සිංහල සායනික හැඳින්වීම')).toBeInTheDocument();
    });
  });

  it('ClinicalNotesPage uses localized labels and placeholders in Tamil without hardcoded English', () => {
    render(
      <NextIntlClientProvider locale="ta" messages={taMessages}>
        <ClinicalNotesPage />
      </NextIntlClientProvider>,
    );

    expect(screen.getByLabelText(taMessages.Wave56.appointmentIdLabel)).toHaveAttribute(
      'placeholder',
      taMessages.Wave56.appointmentIdPlaceholder,
    );
    expect(screen.queryByPlaceholderText('Appointment UUID')).not.toBeInTheDocument();
  });

  it('SiteHeader toggles Workspaces menu and closes it on Escape', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <SiteHeader />
      </NextIntlClientProvider>,
    );

    const workspacesBtn = screen.getByRole('button', { name: enMessages.Common.nav.workspacesLabel });
    expect(workspacesBtn).toHaveAttribute('aria-expanded', 'false');

    fireEvent.click(workspacesBtn);
    expect(workspacesBtn).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('menu', { name: enMessages.Common.nav.workspacesLabel })).toBeInTheDocument();

    fireEvent.keyDown(window, { key: 'Escape' });
    expect(workspacesBtn).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
  });

  it('PractitionersDirectoryPage and ArticlesPage degrade gracefully on fetch failure', async () => {
    vi.mocked(apiClient.GET).mockRejectedValueOnce(new TypeError('Failed to fetch'));
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <PractitionersDirectoryPage />
      </NextIntlClientProvider>,
    );
    await waitFor(() => {
      expect(screen.getByText(enMessages.Practitioners.emptyDirectory)).toBeInTheDocument();
    });

    vi.mocked(apiClient.GET).mockRejectedValueOnce(new TypeError('Failed to fetch'));
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <ArticlesPage />
      </NextIntlClientProvider>,
    );
    await waitFor(() => {
      expect(screen.getByText(enMessages.Wave56.articlesEmpty)).toBeInTheDocument();
    });
  });

  it('HeroSelector switches care paths and updates CTA destination', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <HeroSelector />
      </NextIntlClientProvider>,
    );

    const sponsoredRadio = screen.getByRole('radio', { name: /Employer or NGO/i });
    fireEvent.click(sponsoredRadio);
    expect(sponsoredRadio).toHaveAttribute('aria-checked', 'true');
    const cta = screen.getByRole('link', { name: enMessages.Marketing.selector.sponsoredCta });
    expect(cta).toHaveAttribute('href', '/enroll');
  });

  it('TopicsExplorer switches support focus and FaqAccordion toggles answers', async () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <TopicsExplorer />
        <FaqAccordion />
      </NextIntlClientProvider>,
    );

    const burnoutTab = screen.getByRole('tab', { name: enMessages.Marketing.topics.items.burnout.label });
    fireEvent.click(burnoutTab);
    expect(burnoutTab).toHaveAttribute('aria-selected', 'true');
    await waitFor(() => {
      expect(screen.getByText(enMessages.Marketing.topics.items.burnout.desc)).toBeInTheDocument();
    });

    const q2Btn = screen.getByRole('button', { name: enMessages.Marketing.faq.items.q2.question });
    fireEvent.click(q2Btn);
    expect(q2Btn).toHaveAttribute('aria-expanded', 'true');
    await waitFor(() => {
      expect(screen.getByText(enMessages.Marketing.faq.items.q2.answer)).toBeInTheDocument();
    });
  });
});
