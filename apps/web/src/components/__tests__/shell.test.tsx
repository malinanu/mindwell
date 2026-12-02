import { render, screen, fireEvent } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import taMessages from '../../../messages/ta.json';
import { CrisisBanner } from '../crisis-banner';
import { LanguageSwitcher } from '../language-switcher';

const replaceMock = vi.fn();

vi.mock('@/i18n/routing', () => ({
  routing: { locales: ['en', 'si', 'ta'], defaultLocale: 'en' },
  usePathname: () => '/dashboard',
  useRouter: () => ({ replace: replaceMock }),
}));

describe('Wave 1 Web Shell Components', () => {
  it('renders CrisisBanner and opens Sri Lanka crisis helplines dialog in English', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <CrisisBanner />
      </NextIntlClientProvider>,
    );

    expect(screen.getByText(enMessages.Common.notEmergency)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: enMessages.Common.getHelpNow }));

    expect(screen.getByRole('dialog')).toBeInTheDocument();
    expect(screen.getByText(/1333/)).toBeInTheDocument();
    expect(screen.getByText(/1926/)).toBeInTheDocument();
    expect(screen.getByText(/1990/)).toBeInTheDocument();
  });

  it('renders CrisisBanner in Sinhala and Tamil without missing keys', () => {
    const { rerender } = render(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <CrisisBanner />
      </NextIntlClientProvider>,
    );
    expect(screen.getByText(siMessages.Common.notEmergency)).toBeInTheDocument();

    rerender(
      <NextIntlClientProvider locale="ta" messages={taMessages}>
        <CrisisBanner />
      </NextIntlClientProvider>,
    );
    expect(screen.getByText(taMessages.Common.notEmergency)).toBeInTheDocument();
  });

  it('switches locale via LanguageSwitcher', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <LanguageSwitcher />
      </NextIntlClientProvider>,
    );

    fireEvent.click(screen.getByRole('button', { name: 'සිංහල' }));
    expect(replaceMock).toHaveBeenCalledWith('/dashboard', { locale: 'si' });

    fireEvent.click(screen.getByRole('button', { name: 'தமிழ்' }));
    expect(replaceMock).toHaveBeenCalledWith('/dashboard', { locale: 'ta' });
  });
});
