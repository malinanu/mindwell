import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import PractitionersDirectoryPage from '../../app/[locale]/(marketing)/practitioners/page';
import CrisisConsolePage from '../../app/[locale]/(admin)/console/crisis/page';
import AdminPractitionersPage from '../../app/[locale]/(admin)/console/practitioners/page';

vi.mock('@/lib/api/client', () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({ data: { practitioners: [], flags: [] } }),
    POST: vi.fn().mockResolvedValue({ data: {} }),
  },
}));

describe('Wave 3 Web Pages', () => {
  it('renders PractitionersDirectoryPage in English and Sinhala', () => {
    const { rerender } = render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <PractitionersDirectoryPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: enMessages.Practitioners.directoryTitle })).toBeInTheDocument();

    rerender(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <PractitionersDirectoryPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: siMessages.Practitioners.directoryTitle })).toBeInTheDocument();
  });

  it('renders CrisisConsolePage and AdminPractitionersPage', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <CrisisConsolePage />
        <AdminPractitionersPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: enMessages.Safety.consoleTitle })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Practitioners.verifyQueueTitle })).toBeInTheDocument();
  });
});
