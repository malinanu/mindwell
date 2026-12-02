import { useTranslations } from 'next-intl';
import { Lock, ShieldCheck, Languages } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardDescription, CardTitle } from '@/components/ui/card';

export default function MarketingPage() {
  const t = useTranslations('Marketing');

  return (
    <div className="space-y-16">
      <section className="grid gap-10 border-b border-[#e2ddd4] pb-14 lg:grid-cols-12 lg:items-center">
        <div className="space-y-6 lg:col-span-8">
          <p className="text-xs font-semibold uppercase tracking-widest text-[#1d5b54]">
            {t('heroEyebrow')}
          </p>
          <h1 className="text-3xl font-semibold tracking-tight text-[#1c2526] sm:text-5xl">
            {t('heroTitle')}
          </h1>
          <p className="max-w-2xl text-base text-[#4a5759] sm:text-lg">
            {t('heroSubtitle')}
          </p>
          <div className="flex flex-wrap gap-3 pt-2">
            <Button size="lg">{t('ctaPrimary')}</Button>
            <Button size="lg" variant="outline">
              {t('ctaSecondary')}
            </Button>
          </div>
        </div>

        <div className="rounded-2xl border border-[#e2ddd4] bg-[#f2efe9] p-6 lg:col-span-4">
          <div className="space-y-4 text-sm">
            <div className="flex items-center justify-between border-b border-[#e2ddd4] pb-3">
              <span className="font-medium text-[#1c2526]">PDPA 2027 Ready</span>
              <span className="rounded-full bg-[#1d5b54]/10 px-2.5 py-0.5 text-xs font-medium text-[#1d5b54]">
                Verified
              </span>
            </div>
            <div className="flex items-center justify-between border-b border-[#e2ddd4] pb-3">
              <span className="font-medium text-[#1c2526]">Languages</span>
              <span className="text-[#4a5759]">EN · සිංහල · தமிழ்</span>
            </div>
            <div className="flex items-center justify-between">
              <span className="font-medium text-[#1c2526]">Session Modalities</span>
              <span className="text-[#4a5759]">Text · Voice · Video · SLSL</span>
            </div>
          </div>
        </div>
      </section>

      <section aria-labelledby="pillars-heading" className="space-y-6">
        <h2 id="pillars-heading" className="text-2xl font-semibold tracking-tight text-[#1c2526]">
          {t('pillarsTitle')}
        </h2>
        <div className="grid gap-6 md:grid-cols-3">
          <Card>
            <ShieldCheck className="h-6 w-6 text-[#1d5b54]" aria-hidden="true" />
            <CardTitle className="mt-4">{t('pillar1Title')}</CardTitle>
            <CardDescription>{t('pillar1Desc')}</CardDescription>
          </Card>
          <Card>
            <Lock className="h-6 w-6 text-[#1d5b54]" aria-hidden="true" />
            <CardTitle className="mt-4">{t('pillar2Title')}</CardTitle>
            <CardDescription>{t('pillar2Desc')}</CardDescription>
          </Card>
          <Card>
            <Languages className="h-6 w-6 text-[#1d5b54]" aria-hidden="true" />
            <CardTitle className="mt-4">{t('pillar3Title')}</CardTitle>
            <CardDescription>{t('pillar3Desc')}</CardDescription>
          </Card>
        </div>
      </section>
    </div>
  );
}
