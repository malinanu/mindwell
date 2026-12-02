import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { Card, CardDescription, CardTitle } from '@/components/ui/card';

const CLIENT_LINKS = [
  { href: '/intake', titleKey: 'intakeTitle', descKey: 'intakeDesc' },
  { href: '/matching', titleKey: 'matchingTitle', descKey: 'matchingDesc' },
  { href: '/appointments', titleKey: 'appointmentsTitle', descKey: 'appointmentsDesc' },
  { href: '/room', titleKey: 'roomTitle', descKey: 'roomDesc' },
  { href: '/wallet', titleKey: 'walletTitle', descKey: 'walletDesc' },
  { href: '/billing', titleKey: 'billingTitle', descKey: 'billingDesc' },
  { href: '/wellness', titleKey: 'wellnessTitle', descKey: 'wellnessDesc' },
  { href: '/enroll', titleKey: 'enrollTitle', descKey: 'enrollDesc' },
  { href: '/settings/notifications', titleKey: 'notificationsTitle', descKey: 'notificationsDesc' },
  { href: '/privacy/requests', titleKey: 'privacyTitle', descKey: 'privacyDesc' },
] as const;

export default function ClientDashboardPage() {
  const t = useTranslations('Shells');
  const tHub = useTranslations('Hub');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-[#1c2526]">
          {t('clientTitle')}
        </h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('clientSubtitle')}</p>
      </div>

      <section aria-label={tHub('clientSectionTitle')} className="space-y-3">
        <h2 className="text-sm font-medium uppercase tracking-wide text-[#4a5759]">
          {tHub('clientSectionTitle')}
        </h2>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {CLIENT_LINKS.map((item) => (
            <Link key={item.href} href={item.href} className="block focus:outline-none">
              <Card className="h-full transition-colors hover:border-[#1d5b54]">
                <CardTitle>{tHub(`client.${item.titleKey}`)}</CardTitle>
                <CardDescription className="mt-1.5">
                  {tHub(`client.${item.descKey}`)}
                </CardDescription>
              </Card>
            </Link>
          ))}
        </div>
      </section>
    </div>
  );
}
