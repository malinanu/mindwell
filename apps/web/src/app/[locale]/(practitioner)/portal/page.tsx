import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { Card, CardDescription, CardTitle } from '@/components/ui/card';

const PRACTITIONER_LINKS = [
  { href: '/portal/apply', titleKey: 'applyTitle', descKey: 'applyDesc' },
  { href: '/portal/notes', titleKey: 'notesTitle', descKey: 'notesDesc' },
  { href: '/appointments', titleKey: 'appointmentsTitle', descKey: 'appointmentsDesc' },
  { href: '/room', titleKey: 'roomTitle', descKey: 'roomDesc' },
] as const;

export default function PractitionerPortalPage() {
  const t = useTranslations('Shells');
  const tHub = useTranslations('Hub');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-[#1c2526]">
          {t('practitionerTitle')}
        </h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('practitionerSubtitle')}</p>
      </div>

      <section aria-label={tHub('practitionerSectionTitle')} className="space-y-3">
        <h2 className="text-sm font-medium uppercase tracking-wide text-[#4a5759]">
          {tHub('practitionerSectionTitle')}
        </h2>
        <div className="grid gap-4 sm:grid-cols-2">
          {PRACTITIONER_LINKS.map((item) => (
            <Link key={item.href} href={item.href} className="block focus:outline-none">
              <Card className="h-full transition-colors hover:border-[#1d5b54]">
                <CardTitle>{tHub(`practitioner.${item.titleKey}`)}</CardTitle>
                <CardDescription className="mt-1.5">
                  {tHub(`practitioner.${item.descKey}`)}
                </CardDescription>
              </Card>
            </Link>
          ))}
        </div>
      </section>
    </div>
  );
}
