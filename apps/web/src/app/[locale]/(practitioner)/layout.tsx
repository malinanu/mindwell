import { useTranslations } from 'next-intl';
import { WorkspaceNav } from '@/components/workspace-nav';

export default function PractitionerLayout({ children }: { children: React.ReactNode }) {
  const t = useTranslations('Hub');
  const tCommon = useTranslations('Common');

  const items = [
    { href: '/portal', label: tCommon('nav.practitioner') },
    { href: '/portal/apply', label: t('practitioner.applyTitle') },
    { href: '/portal/notes', label: t('practitioner.notesTitle') },
    { href: '/appointments', label: t('practitioner.appointmentsTitle') },
    { href: '/room', label: t('practitioner.roomTitle') },
  ];

  return (
    <main id="main-content" className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6 md:py-10">
      <WorkspaceNav items={items} ariaLabel={t('practitionerSectionTitle')} />
      {children}
    </main>
  );
}
