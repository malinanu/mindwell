import { useTranslations } from 'next-intl';
import { WorkspaceNav } from '@/components/workspace-nav';

export default function ClientLayout({ children }: { children: React.ReactNode }) {
  const t = useTranslations('Hub');
  const tCommon = useTranslations('Common');

  const items = [
    { href: '/dashboard', label: tCommon('nav.client') },
    { href: '/intake', label: t('client.intakeTitle') },
    { href: '/matching', label: t('client.matchingTitle') },
    { href: '/appointments', label: t('client.appointmentsTitle') },
    { href: '/room', label: t('client.roomTitle') },
    { href: '/wallet', label: t('client.walletTitle') },
    { href: '/billing', label: t('client.billingTitle') },
    { href: '/wellness', label: t('client.wellnessTitle') },
  ];

  return (
    <main id="main-content" className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6 md:py-10">
      <WorkspaceNav items={items} ariaLabel={t('clientSectionTitle')} />
      {children}
    </main>
  );
}
