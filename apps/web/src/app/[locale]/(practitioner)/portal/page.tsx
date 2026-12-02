import { Calendar, ClipboardCheck, FileText, MessageSquare } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { Card, CardDescription, CardTitle } from '@/components/ui/card';
import { PractitionerWorkspacePanels } from '@/components/practitioner-workspace-panels';

const PRACTITIONER_LINKS = [
  { href: '/portal/apply', titleKey: 'applyTitle', descKey: 'applyDesc', icon: ClipboardCheck },
  { href: '/portal/notes', titleKey: 'notesTitle', descKey: 'notesDesc', icon: FileText },
  { href: '/appointments', titleKey: 'appointmentsTitle', descKey: 'appointmentsDesc', icon: Calendar },
  { href: '/room', titleKey: 'roomTitle', descKey: 'roomDesc', icon: MessageSquare },
] as const;

export default function PractitionerPortalPage() {
  const t = useTranslations('Shells');
  const tHub = useTranslations('Hub');

  return (
    <div className="space-y-8">
      <header className="max-w-[65ch] space-y-1.5">
        <h1 className="text-3xl font-semibold tracking-tight text-[#1C2526]">
          {t('practitionerTitle')}
        </h1>
        <p className="text-base text-[#4A5759]">{t('practitionerSubtitle')}</p>
      </header>

      <section aria-label={tHub('practitionerSectionTitle')} className="space-y-4">
        <h2 className="text-sm font-semibold uppercase tracking-wider text-[#4A5759]">
          {tHub('practitionerSectionTitle')}
        </h2>
        <div className="grid gap-4 sm:grid-cols-2">
          {PRACTITIONER_LINKS.map((item) => {
            const Icon = item.icon;
            return (
              <Link key={item.href} href={item.href} className="group block focus:outline-none">
                <Card
                  variant="elevated"
                  className="h-full transition-all duration-200 group-hover:border-[#164E47]/50 group-focus-visible:ring-2 group-focus-visible:ring-[#164E47]"
                >
                  <span className="inline-flex h-10 w-10 items-center justify-center rounded-xl bg-[#F1EFEA] text-[#164E47] transition-colors group-hover:bg-[#164E47] group-hover:text-white">
                    <Icon className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
                  </span>
                  <CardTitle className="mt-4">{tHub(`practitioner.${item.titleKey}`)}</CardTitle>
                  <CardDescription className="mt-1.5">
                    {tHub(`practitioner.${item.descKey}`)}
                  </CardDescription>
                </Card>
              </Link>
            );
          })}
        </div>
      </section>

      <PractitionerWorkspacePanels />
    </div>
  );
}
