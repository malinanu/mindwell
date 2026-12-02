import { useTranslations } from 'next-intl';
import { Card, CardDescription, CardTitle } from '@/components/ui/card';

export default function PractitionerPortalPage() {
  const t = useTranslations('Shells');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-[#1c2526]">
          {t('practitionerTitle')}
        </h1>
        <p className="mt-1 text-sm text-[#4a5759]">{t('practitionerSubtitle')}</p>
      </div>
      <Card>
        <CardTitle>{t('practitionerTitle')}</CardTitle>
        <CardDescription>{t('statusReady')}</CardDescription>
      </Card>
    </div>
  );
}
