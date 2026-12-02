import type { Metadata } from 'next';
import {
  Noto_Sans,
  Noto_Sans_Sinhala,
  Noto_Sans_Tamil,
  Plus_Jakarta_Sans,
} from 'next/font/google';
import { NextIntlClientProvider } from 'next-intl';
import { getMessages, getTranslations } from 'next-intl/server';
import { notFound } from 'next/navigation';
import { routing, type Locale } from '@/i18n/routing';
import { Providers } from '@/components/providers';
import { CrisisBanner } from '@/components/crisis-banner';
import { SiteHeader } from '@/components/site-header';
import { SiteFooter } from '@/components/site-footer';
import '../globals.css';

const jakarta = Plus_Jakarta_Sans({
  subsets: ['latin'],
  weight: ['400', '500', '600', '700'],
  variable: '--font-jakarta',
  display: 'swap',
});

const notoSans = Noto_Sans({
  subsets: ['latin'],
  weight: ['400', '500', '600', '700'],
  variable: '--font-noto-sans',
  display: 'swap',
});

const notoSinhala = Noto_Sans_Sinhala({
  subsets: ['sinhala'],
  weight: ['400', '500', '600', '700'],
  variable: '--font-noto-sinhala',
  display: 'swap',
});

const notoTamil = Noto_Sans_Tamil({
  subsets: ['tamil'],
  weight: ['400', '500', '600', '700'],
  variable: '--font-noto-tamil',
  display: 'swap',
});

export const metadata: Metadata = {
  title: 'MindWell Sri Lanka',
  description: 'Confidential online therapy and counselling in Sinhala, Tamil, and English.',
  icons: {
    icon: '/icon.svg',
  },
};

export default async function LocaleLayout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  if (!routing.locales.includes(locale as Locale)) {
    notFound();
  }

  const messages = await getMessages();
  const t = await getTranslations({ locale, namespace: 'Common' });

  return (
    <html
      lang={locale}
      suppressHydrationWarning
      className={`${jakarta.variable} ${notoSans.variable} ${notoSinhala.variable} ${notoTamil.variable}`}
    >
      <body
        suppressHydrationWarning
        className="min-h-[100dvh] bg-[#F9F8F6] text-[#1C2526]"
      >
        <NextIntlClientProvider messages={messages}>
          <Providers>
            <a
              href="#main-content"
              className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-full focus:bg-[#164E47] focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-white focus:shadow-lg"
            >
              {t('skipToContent')}
            </a>
            <div className="flex min-h-[100dvh] flex-col">
              <CrisisBanner />
              <SiteHeader />
              {children}
              <SiteFooter />
            </div>
          </Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
