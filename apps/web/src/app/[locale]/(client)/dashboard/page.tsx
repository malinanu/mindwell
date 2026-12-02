import {
  ArrowUpRight,
  Bell,
  Building2,
  Calendar,
  ClipboardList,
  CreditCard,
  HeartPulse,
  MessageSquare,
  Shield,
  Users,
  Wallet,
} from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { Card, CardDescription, CardTitle } from '@/components/ui/card';

const CARE_TOOLS = [
  { href: '/intake', titleKey: 'intakeTitle', descKey: 'intakeDesc', icon: ClipboardList },
  { href: '/matching', titleKey: 'matchingTitle', descKey: 'matchingDesc', icon: Users },
  { href: '/appointments', titleKey: 'appointmentsTitle', descKey: 'appointmentsDesc', icon: Calendar },
  { href: '/room', titleKey: 'roomTitle', descKey: 'roomDesc', icon: MessageSquare },
  { href: '/wellness', titleKey: 'wellnessTitle', descKey: 'wellnessDesc', icon: HeartPulse },
] as const;

const ACCOUNT_TOOLS = [
  { href: '/wallet', titleKey: 'walletTitle', descKey: 'walletDesc', icon: Wallet },
  { href: '/billing', titleKey: 'billingTitle', descKey: 'billingDesc', icon: CreditCard },
  { href: '/enroll', titleKey: 'enrollTitle', descKey: 'enrollDesc', icon: Building2 },
  { href: '/settings/notifications', titleKey: 'notificationsTitle', descKey: 'notificationsDesc', icon: Bell },
  { href: '/privacy/requests', titleKey: 'privacyTitle', descKey: 'privacyDesc', icon: Shield },
] as const;

export default function ClientDashboardPage() {
  const t = useTranslations('Shells');
  const tHub = useTranslations('Hub');

  return (
    <div className="space-y-10">
      <header className="max-w-[65ch] space-y-1.5">
        <h1 className="text-3xl font-semibold tracking-tight text-[#1C2526]">
          {t('clientTitle')}
        </h1>
        <p className="text-base text-[#4A5759]">{t('clientSubtitle')}</p>
      </header>

      {/* Featured Next Step in Care */}
      <Card variant="bezel">
        <div className="flex flex-col justify-between gap-6 md:flex-row md:items-center">
          <div className="max-w-[56ch] space-y-2">
            <p className="text-xs font-semibold uppercase tracking-wider text-[#164E47]">
              {tHub('nextStepEyebrow')}
            </p>
            <h2 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
              {tHub('nextStepTitle')}
            </h2>
            <p className="text-sm leading-relaxed text-[#4A5759]">{tHub('nextStepDesc')}</p>
          </div>
          <div className="flex flex-wrap gap-3">
            <Link
              href="/intake"
              className="group inline-flex min-h-[44px] items-center gap-2 rounded-full bg-[#164E47] py-2 pl-5 pr-2 text-sm font-medium text-white transition-all hover:bg-[#103D37]"
            >
              <span>{tHub('client.intakeTitle')}</span>
              <span className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-white/15">
                <ArrowUpRight className="h-3.5 w-3.5" strokeWidth={1.5} aria-hidden="true" />
              </span>
            </Link>
            <Link
              href="/room"
              className="inline-flex min-h-[44px] items-center rounded-full border border-[#D6CFC2] bg-[#F9F8F6] px-5 py-2 text-sm font-medium text-[#1C2526] transition-colors hover:bg-[#F1EFEA]"
            >
              {tHub('client.roomTitle')}
            </Link>
          </div>
        </div>
      </Card>

      <section aria-label={tHub('clientSectionTitle')} className="space-y-8">
        <div className="space-y-4">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-[#4A5759]">
            {tHub('clientSectionTitle')}
          </h2>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {CARE_TOOLS.map((item) => {
              const Icon = item.icon;
              return (
                <Link key={item.href} href={item.href} className="group block focus:outline-none">
                  <Card className="h-full transition-all duration-200 group-hover:border-[#164E47]/50 group-hover:shadow-[0_8px_24px_-12px_rgba(22,78,71,0.16)] group-focus-visible:ring-2 group-focus-visible:ring-[#164E47]">
                    <span className="inline-flex h-10 w-10 items-center justify-center rounded-xl bg-[#F1EFEA] text-[#164E47] transition-colors group-hover:bg-[#164E47] group-hover:text-white">
                      <Icon className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
                    </span>
                    <CardTitle className="mt-4">{tHub(`client.${item.titleKey}`)}</CardTitle>
                    <CardDescription className="mt-1.5">
                      {tHub(`client.${item.descKey}`)}
                    </CardDescription>
                  </Card>
                </Link>
              );
            })}
          </div>
        </div>

        <div className="space-y-4">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-[#4A5759]">
            {tHub('clientAccountSectionTitle')}
          </h2>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {ACCOUNT_TOOLS.map((item) => {
              const Icon = item.icon;
              return (
                <Link key={item.href} href={item.href} className="group block focus:outline-none">
                  <Card
                    variant="surface"
                    className="h-full transition-all duration-200 group-hover:border-[#164E47]/50 group-hover:bg-white group-focus-visible:ring-2 group-focus-visible:ring-[#164E47]"
                  >
                    <span className="inline-flex h-10 w-10 items-center justify-center rounded-xl bg-white text-[#164E47]">
                      <Icon className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
                    </span>
                    <CardTitle className="mt-4">{tHub(`client.${item.titleKey}`)}</CardTitle>
                    <CardDescription className="mt-1.5">
                      {tHub(`client.${item.descKey}`)}
                    </CardDescription>
                  </Card>
                </Link>
              );
            })}
          </div>
        </div>
      </section>
    </div>
  );
}
