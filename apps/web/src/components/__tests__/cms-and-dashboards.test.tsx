import { fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import AdminCmsPage from '../../app/[locale]/(admin)/console/cms/page';
import AdminConsolePage from '../../app/[locale]/(admin)/console/page';
import OrgPortalPage from '../../app/[locale]/(admin)/console/orgs/page';
import PractitionerPortalPage from '../../app/[locale]/(practitioner)/portal/page';
import { MarkdownContent } from '../markdown-content';

vi.mock('@/lib/api/client', () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({ data: { articles: [], configs: [], users: [], sessions: [], entries: [] } }),
    POST: vi.fn().mockResolvedValue({ data: {} }),
    PUT: vi.fn().mockResolvedValue({ data: {} }),
  },
}));

describe('CMS & Dashboard Completion', () => {
  it('renders MarkdownContent safely and strips javascript: and protocol-relative links', () => {
    render(
      <MarkdownContent
        content={
          '## Heading\n\n- First item\n\n[Click](javascript:alert(1)), [Proto](//evil.com), and [Safe](https://mindwell.lk)'
        }
      />,
    );
    expect(screen.getByRole('heading', { name: 'Heading' })).toBeInTheDocument();
    expect(screen.getByText('First item')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Click' })).toHaveAttribute('href', '#');
    expect(screen.getByRole('link', { name: 'Proto' })).toHaveAttribute('href', '#');
    expect(screen.getByRole('link', { name: 'Safe' })).toHaveAttribute('href', 'https://mindwell.lk');
  });

  it('renders AdminCmsPage with Write and Preview tabs', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <AdminCmsPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: enMessages.Cms.title })).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: enMessages.Cms.previewTab }));
    expect(screen.getByRole('heading', { name: enMessages.Cms.untitledPreview })).toBeInTheDocument();
  });

  it('renders upgraded AdminConsolePage, OrgPortalPage, and PractitionerPortalPage', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <AdminConsolePage />
        <OrgPortalPage />
        <PractitionerPortalPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('button', { name: enMessages.Admin.navOperations })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Orgs.createProgramHeading })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Orgs.generateCodesHeading })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Practitioners.profileHeading })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Practitioners.availabilityHeading })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Practitioners.credentialHeading })).toBeInTheDocument();
  });

  it('switches help_numbers locale in AdminConsolePage without re-fetching /admin/config', async () => {
    const { apiClient } = await import('@/lib/api/client');
    const getMock = vi.mocked(apiClient.GET);
    getMock.mockClear();
    getMock.mockResolvedValue({
      data: {
        configs: [
          {
            key: 'help_numbers',
            version: 1,
            reason: 'init',
            updated_at: '2026-12-02T00:00:00Z',
            value: {
              en: {
                not_emergency_notice: 'English custom notice',
                lines: [{ number: '1333', label: 'CCCline', description: '24/7' }],
              },
            },
          },
        ],
      },
    } as never);

    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <AdminConsolePage />
      </NextIntlClientProvider>,
    );

    fireEvent.click(screen.getByRole('button', { name: enMessages.Admin.navConfig }));
    await screen.findByDisplayValue('English custom notice');
    expect(getMock).toHaveBeenCalledTimes(1);

    // Switching to unconfigured 'si' should reset to default notice, not stay on 'English custom notice', and not re-fetch
    fireEvent.change(screen.getByLabelText(enMessages.Admin.configLocaleLabel), { target: { value: 'si' } });
    expect(screen.queryByDisplayValue('English custom notice')).not.toBeInTheDocument();
    expect(getMock).toHaveBeenCalledTimes(1);

    // Typing in config key should not re-fetch
    fireEvent.change(screen.getByLabelText(enMessages.Admin.configKeyLabel), { target: { value: 'custom_key' } });
    expect(getMock).toHaveBeenCalledTimes(1);
  });
});
