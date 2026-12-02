import { useTranslations } from 'next-intl';
import { WorkspaceNav } from '@/components/workspace-nav';

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const t = useTranslations('Hub');
  const tCommon = useTranslations('Common');

  const items = [
    { href: '/console', label: tCommon('nav.admin') },
    { href: '/console/crisis', label: t('admin.crisis') },
    { href: '/console/practitioners', label: t('admin.practitioners') },
    { href: '/console/orgs', label: t('admin.orgs') },
    { href: '/console/cms', label: t('admin.cms') },
  ];

  return (
    <main id="main-content" className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6 md:py-10">
      <WorkspaceNav items={items} ariaLabel={t('adminLinksLabel')} />
      {children}
    </main>
  );
}
