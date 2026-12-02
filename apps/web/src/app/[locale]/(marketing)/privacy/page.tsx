import { Cookie, FileCheck2, Lock, Mail } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Card } from '@/components/ui/card';

// TODO(MW-Q-12): Replace placeholder DPO contact details once the Data Protection Officer is formally named.
export default function PrivacyPage() {
  const t = useTranslations('Privacy');

  const sections = [
    { icon: Cookie, title: t('cookiesTitle'), body: t('cookiesBody') },
    { icon: Lock, title: t('encryptionTitle'), body: t('encryptionBody') },
    { icon: FileCheck2, title: t('rightsTitle'), body: t('rightsBody') },
    { icon: Mail, title: t('dpoTitle'), body: t('dpoBody') },
  ];

  return (
    <div className="mx-auto max-w-3xl space-y-8 px-4 py-12 sm:px-6">
      <header className="max-w-[65ch] space-y-3 border-b border-[#E2DDD4] pb-6">
        <h1 className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl">
          {t('title')}
        </h1>
        <p className="text-base leading-relaxed text-[#4A5759]">{t('subtitle')}</p>
      </header>

      <div className="space-y-5">
        {sections.map((section) => {
          const Icon = section.icon;
          return (
            <Card key={section.title} variant="elevated" className="p-6 sm:p-7">
              <div className="flex items-start gap-4">
                <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-[#F1EFEA] text-[#164E47]">
                  <Icon className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
                </span>
                <div className="max-w-[65ch] space-y-2">
                  <h2 className="text-lg font-semibold text-[#1C2526]">{section.title}</h2>
                  <p className="text-sm leading-relaxed text-[#4A5759]">{section.body}</p>
                </div>
              </div>
            </Card>
          );
        })}
      </div>
    </div>
  );
}
