import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import taMessages from '../../../messages/ta.json';
import SignupPage from '../../app/[locale]/(marketing)/auth/signup/page';
import LoginPage from '../../app/[locale]/(marketing)/auth/login/page';
import PrivacyPage from '../../app/[locale]/(marketing)/privacy/page';
import AdminConsolePage from '../../app/[locale]/(admin)/console/page';

vi.mock('@/i18n/routing', () => ({
  routing: { locales: ['en', 'si', 'ta'], defaultLocale: 'en' },
  usePathname: () => '/auth/signup',
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  Link: ({ children, href }: { children: React.ReactNode; href: string }) => <a href={href}>{children}</a>,
}));

describe('Wave 2 Web Pages', () => {
  it('renders SignupPage in English and Sinhala with 18+ notice', () => {
    const { rerender } = render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <SignupPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: enMessages.Auth.signupTitle })).toBeInTheDocument();
    expect(screen.getByText(enMessages.Auth.underAgeNotice)).toBeInTheDocument();

    rerender(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <SignupPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: siMessages.Auth.signupTitle })).toBeInTheDocument();
  });

  it('renders LoginPage and PrivacyPage in Tamil', () => {
    render(
      <NextIntlClientProvider locale="ta" messages={taMessages}>
        <LoginPage />
        <PrivacyPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: taMessages.Auth.loginTitle })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: taMessages.Privacy.title })).toBeInTheDocument();
  });

  it('renders AdminConsolePage with role-aware tabs', () => {
    render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <AdminConsolePage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('button', { name: enMessages.Admin.navUsers })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: enMessages.Admin.navConfig })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: enMessages.Admin.navAudit })).toBeInTheDocument();
  });
});
