import { useTranslations } from 'next-intl';
import { Card } from '@/components/ui/card';

// TODO(MW-Q-12): Replace placeholder DPO contact details once the Data Protection Officer is formally named.
export default function PrivacyPage() {
  const t = useTranslations('Privacy');

  return (
    <main className="mx-auto max-w-3xl space-y-6 px-4 py-12">
      <header className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight text-[#1c2526]">{t('title')}</h1>
        <p className="text-base text-[#4a5759]">{t('subtitle')}</p>
      </header>

      <Card className="border-[#e2ddd4] bg-white p-6">
        <h2 className="text-lg font-semibold text-[#1c2526]">{t('cookiesTitle')}</h2>
        <p className="mt-2 text-sm leading-relaxed text-[#4a5759]">{t('cookiesBody')}</p>
      </Card>

      <Card className="border-[#e2ddd4] bg-white p-6">
        <h2 className="text-lg font-semibold text-[#1c2526]">{t('encryptionTitle')}</h2>
        <p className="mt-2 text-sm leading-relaxed text-[#4a5759]">{t('encryptionBody')}</p>
      </Card>

      <Card className="border-[#e2ddd4] bg-white p-6">
        <h2 className="text-lg font-semibold text-[#1c2526]">{t('rightsTitle')}</h2>
        <p className="mt-2 text-sm leading-relaxed text-[#4a5759]">{t('rightsBody')}</p>
      </Card>

      <Card className="border-[#e2ddd4] bg-white p-6">
        <h2 className="text-lg font-semibold text-[#1c2526]">{t('dpoTitle')}</h2>
        <p className="mt-2 text-sm leading-relaxed text-[#4a5759]">{t('dpoBody')}</p>
      </Card>
    </main>
  );
}
