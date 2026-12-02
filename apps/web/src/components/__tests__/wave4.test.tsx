import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import enMessages from '../../../messages/en.json';
import siMessages from '../../../messages/si.json';
import WalletPage from '../../app/[locale]/(client)/wallet/page';
import IntakePage from '../../app/[locale]/(client)/intake/page';
import RoomPage from '../../app/[locale]/(client)/room/page';

vi.mock('@/lib/api/client', () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({ data: { total: 3, entries: [], version: 1, questions: [], rooms: [], messages: [] } }),
    POST: vi.fn().mockResolvedValue({ data: {} }),
  },
}));

describe('Wave 4 Care Loop Web Pages', () => {
  it('renders WalletPage, IntakePage, and RoomPage in English and Sinhala', () => {
    const { rerender } = render(
      <NextIntlClientProvider locale="en" messages={enMessages}>
        <WalletPage />
        <IntakePage />
        <RoomPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: enMessages.Care.walletTitle })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Care.intakeTitle })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: enMessages.Care.roomTitle })).toBeInTheDocument();

    rerender(
      <NextIntlClientProvider locale="si" messages={siMessages}>
        <WalletPage />
      </NextIntlClientProvider>,
    );
    expect(screen.getByRole('heading', { name: siMessages.Care.walletTitle })).toBeInTheDocument();
  });
});
