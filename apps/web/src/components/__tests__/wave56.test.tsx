import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import BillingPage from '../../app/[locale]/(client)/billing/page';
import WellnessPage from '../../app/[locale]/(client)/wellness/page';
import ArticlesPage from '../../app/[locale]/(marketing)/articles/page';

vi.mock('@/lib/api/client', () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({ data: { plans: [], invoices: [], articles: [], requests: [] } }),
    POST: vi.fn().mockResolvedValue({ data: {} }),
  },
}));

describe('Wave 5 & 6 Web Pages', () => {
  it('renders BillingPage, WellnessPage, and ArticlesPage in English and Sinhala', () => {
    const { rerender } = render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <BillingPage />
        <WellnessPage />
        <ArticlesPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: enMessages.Wave56.billingTitle })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Wave56.wellnessTitle })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Wave56.articlesTitle })).toBeInTheDocument();

    rerender(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <BillingPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: siMessages.Wave56.billingTitle })).toBeInTheDocument();
  });
});
