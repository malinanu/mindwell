import { ShieldCheck } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Card } from '@/components/ui/card';

export function AuthSplitShell({ children }: { children: React.ReactNode }) {
  const t = useTranslations('Auth');

  return (
    <div className="mx-auto grid max-w-5xl items-start gap-8 px-4 py-10 sm:px-6 lg:grid-cols-12 lg:py-16">
      <aside className="hidden rounded-[2rem] bg-[#164E47] p-8 text-white lg:col-span-5 lg:flex lg:min-h-[480px] lg:flex-col lg:justify-between">
        <div className="space-y-4">
          <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-white/12">
            <ShieldCheck className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
          </span>
          <h2 className="text-2xl font-semibold tracking-tight">{t('trustPanelTitle')}</h2>
          <p className="text-sm leading-relaxed text-white/85">{t('trustPanelBody')}</p>
        </div>
        <div className="border-t border-white/15 pt-5 text-xs leading-relaxed text-white/80">
          {t('trustPanelFooter')}
        </div>
      </aside>

      <div className="lg:col-span-7">
        <Card variant="bezel">{children}</Card>
      </div>
    </div>
  );
}
