import Image from 'next/image';
import {
  ArrowUpRight,
  ChatsCircle,
  CheckCircle,
  Ear,
  LockKey,
  Microphone,
  Notebook,
  ShieldCheck,
  VideoCamera,
} from '@phosphor-icons/react/dist/ssr';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { Reveal } from '@/components/ui/reveal';
import { HeroSelector } from '@/components/marketing/hero-selector';
import { TopicsExplorer } from '@/components/marketing/topics-explorer';
import { FaqAccordion } from '@/components/marketing/faq-accordion';

export default function MarketingPage() {
  const t = useTranslations('Marketing');

  return (
    <div className="overflow-x-clip">
      {/* 1. Asymmetric Split Hero with BetterHelp-style Care-Path Selector */}
      <section className="mx-auto grid min-h-[calc(100dvh-116px)] max-w-7xl items-center gap-12 px-4 py-12 sm:px-6 lg:grid-cols-12 lg:gap-14 lg:py-16">
        <div className="space-y-6 lg:col-span-6">
          <p className="inline-flex items-center gap-2 rounded-full border border-[#D6CFC2] bg-[#F1EFEA] px-3.5 py-1 text-[11px] font-semibold uppercase tracking-[0.18em] text-[#164E47]">
            {t('heroEyebrow')}
          </p>
          <h1 className="text-4xl font-semibold leading-[1.06] tracking-tight text-[#1C2526] sm:text-5xl lg:text-[3.4rem]">
            {t('heroTitle')}
          </h1>
          <p className="max-w-[54ch] text-base leading-relaxed text-[#4A5759] sm:text-lg">
            {t('heroSubtitle')}
          </p>

          <HeroSelector />
        </div>

        <div className="lg:col-span-6">
          <div className="rounded-[2rem] bg-[#164E47]/[0.05] p-2 ring-1 ring-[#164E47]/10">
            <div className="overflow-hidden rounded-[calc(2rem-0.5rem)] border border-[#E2DDD4] bg-white shadow-[inset_0_1px_1px_rgba(255,255,255,0.65),0_24px_54px_-24px_rgba(22,78,71,0.24)]">
              <Image
                src="/images/sanctuary-calm.jpg"
                alt={t('heroImageAlt')}
                width={1024}
                height={768}
                priority
                className="aspect-[4/3] w-full object-cover"
              />
              <div className="grid grid-cols-3 divide-x divide-[#E2DDD4] border-t border-[#E2DDD4] bg-[#F9F8F6] px-4 py-4 text-center text-xs">
                <div>
                  <p className="font-semibold text-[#164E47]">{t('trustPdpaValue')}</p>
                  <p className="mt-0.5 text-[#4A5759]">{t('trustPdpaLabel')}</p>
                </div>
                <div>
                  <p className="font-semibold text-[#1C2526]">EN · සිංහල · தமிழ்</p>
                  <p className="mt-0.5 text-[#4A5759]">{t('trustLangLabel')}</p>
                </div>
                <div>
                  <p className="font-semibold text-[#1C2526]">18+</p>
                  <p className="mt-0.5 text-[#4A5759]">{t('trustAgeLabel')}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* 2. Grounded Credibility & Platform Pillars Strip */}
      <section aria-label={t('pillarsTitle')} className="border-y border-[#E2DDD4] bg-white/80 py-10">
        <div className="mx-auto grid max-w-7xl grid-cols-2 gap-6 px-4 sm:px-6 lg:grid-cols-4 lg:gap-8">
          <div className="space-y-1">
            <p className="text-lg font-semibold tracking-tight text-[#164E47]">
              {t('trustStrip.languagesVal')}
            </p>
            <p className="text-xs leading-relaxed text-[#4A5759] sm:text-sm">
              {t('trustStrip.languagesDesc')}
            </p>
          </div>
          <div className="space-y-1">
            <p className="text-lg font-semibold tracking-tight text-[#1C2526]">
              {t('trustStrip.credentialsVal')}
            </p>
            <p className="text-xs leading-relaxed text-[#4A5759] sm:text-sm">
              {t('trustStrip.credentialsDesc')}
            </p>
          </div>
          <div className="space-y-1">
            <p className="text-lg font-semibold tracking-tight text-[#1C2526]">
              {t('trustStrip.privacyVal')}
            </p>
            <p className="text-xs leading-relaxed text-[#4A5759] sm:text-sm">
              {t('trustStrip.privacyDesc')}
            </p>
          </div>
          <div className="space-y-1">
            <p className="text-lg font-semibold tracking-tight text-[#B85D3B]">
              {t('trustStrip.pricingVal')}
            </p>
            <p className="text-xs leading-relaxed text-[#4A5759] sm:text-sm">
              {t('trustStrip.pricingDesc')}
            </p>
          </div>
        </div>
      </section>

      {/* 3. Care Modalities Asymmetric Bento Grid */}
      <section aria-labelledby="modalities-heading" className="bg-[#F1EFEA]/65 py-24 lg:py-32">
        <div className="mx-auto max-w-7xl px-4 sm:px-6">
          <Reveal>
            <div className="max-w-[65ch] space-y-3">
              <h2
                id="modalities-heading"
                className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl"
              >
                {t('modalitiesTitle')}
              </h2>
              <p className="text-base text-[#4A5759]">{t('modalitiesSubtitle')}</p>
            </div>
          </Reveal>

          <div className="mt-12 grid grid-cols-1 gap-5 md:grid-cols-12">
            {/* Primary Dark Teal Feature Tile */}
            <Reveal className="md:col-span-7">
              <div className="rounded-[2rem] bg-[#164E47]/10 p-1.5 ring-1 ring-[#164E47]/15 h-full">
                <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.375rem)] bg-[#164E47] p-7 text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.14)] sm:p-8">
                  <div className="flex items-center justify-between">
                    <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-white/12">
                      <ChatsCircle className="h-5 w-5" weight="light" aria-hidden="true" />
                    </span>
                    <span className="rounded-full bg-white/12 px-3 py-1 text-xs font-medium tabular-nums">
                      24/7
                    </span>
                  </div>
                  <div className="mt-10 space-y-2">
                    <h3 className="text-2xl font-semibold tracking-tight">{t('bentoRoomTitle')}</h3>
                    <p className="max-w-[52ch] text-sm leading-relaxed text-white/85">
                      {t('bentoRoomDesc')}
                    </p>
                  </div>
                </div>
              </div>
            </Reveal>

            {/* Video Tile */}
            <Reveal className="md:col-span-5" delayMs={80}>
              <div className="rounded-[2rem] bg-[#164E47]/[0.04] p-1.5 ring-1 ring-[#164E47]/10 h-full">
                <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.375rem)] border border-[#E2DDD4] bg-white p-7 sm:p-8">
                  <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-[#F1EFEA] text-[#164E47]">
                    <VideoCamera className="h-5 w-5" weight="light" aria-hidden="true" />
                  </span>
                  <div className="mt-8 space-y-2">
                    <h3 className="text-xl font-semibold tracking-tight text-[#1C2526]">
                      {t('bentoVideoTitle')}
                    </h3>
                    <p className="text-sm leading-relaxed text-[#4A5759]">{t('bentoVideoDesc')}</p>
                  </div>
                </div>
              </div>
            </Reveal>

            {/* Voice Tile */}
            <Reveal className="md:col-span-4" delayMs={120}>
              <div className="rounded-[2rem] bg-[#164E47]/[0.04] p-1.5 ring-1 ring-[#164E47]/10 h-full">
                <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.375rem)] border border-[#E2DDD4] bg-white p-7">
                  <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-[#F1EFEA] text-[#164E47]">
                    <Microphone className="h-5 w-5" weight="light" aria-hidden="true" />
                  </span>
                  <div className="mt-8 space-y-2">
                    <h3 className="text-lg font-semibold text-[#1C2526]">{t('bentoVoiceTitle')}</h3>
                    <p className="text-sm leading-relaxed text-[#4A5759]">{t('bentoVoiceDesc')}</p>
                  </div>
                </div>
              </div>
            </Reveal>

            {/* Text Tile */}
            <Reveal className="md:col-span-4" delayMs={160}>
              <div className="rounded-[2rem] bg-[#164E47]/[0.04] p-1.5 ring-1 ring-[#164E47]/10 h-full">
                <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.375rem)] border border-[#E2DDD4] bg-[#F9F8F6] p-7">
                  <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-white text-[#B85D3B] ring-1 ring-[#E2DDD4]">
                    <Notebook className="h-5 w-5" weight="light" aria-hidden="true" />
                  </span>
                  <div className="mt-8 space-y-2">
                    <h3 className="text-lg font-semibold text-[#1C2526]">{t('bentoTextTitle')}</h3>
                    <p className="text-sm leading-relaxed text-[#4A5759]">{t('bentoTextDesc')}</p>
                  </div>
                </div>
              </div>
            </Reveal>

            {/* Sri Lankan Sign Language Tile */}
            <Reveal className="md:col-span-4" delayMs={200}>
              <div className="rounded-[2rem] bg-[#164E47]/[0.04] p-1.5 ring-1 ring-[#164E47]/10 h-full">
                <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.375rem)] border border-[#E2DDD4] bg-white p-7">
                  <span className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-[#B85D3B]/12 text-[#8F4124]">
                    <Ear className="h-5 w-5" weight="light" aria-hidden="true" />
                  </span>
                  <div className="mt-8 space-y-2">
                    <h3 className="text-lg font-semibold text-[#1C2526]">{t('bentoSlslTitle')}</h3>
                    <p className="text-sm leading-relaxed text-[#4A5759]">{t('bentoSlslDesc')}</p>
                  </div>
                </div>
              </div>
            </Reveal>
          </div>
        </div>
      </section>

      {/* 4. 3-Step Care Journey */}
      <section aria-labelledby="journey-heading" className="mx-auto max-w-7xl px-4 py-24 sm:px-6 lg:py-32">
        <div className="grid items-center gap-12 lg:grid-cols-12">
          <Reveal className="lg:col-span-5">
            <div className="rounded-[2rem] bg-[#164E47]/[0.04] p-2 ring-1 ring-[#164E47]/10">
              <Image
                src="/images/care-journey.svg"
                alt={t('journeyImageAlt')}
                width={800}
                height={600}
                className="aspect-[4/3] w-full rounded-[calc(2rem-0.5rem)] border border-[#E2DDD4] object-cover"
              />
            </div>
          </Reveal>

          <div className="space-y-8 lg:col-span-7">
            <Reveal>
              <div className="space-y-3">
                <h2
                  id="journey-heading"
                  className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl"
                >
                  {t('journeyTitle')}
                </h2>
                <p className="max-w-[60ch] text-base text-[#4A5759]">{t('journeySubtitle')}</p>
              </div>
            </Reveal>

            <ol className="divide-y divide-[#E2DDD4] border-y border-[#E2DDD4]">
              <li className="flex gap-5 py-6">
                <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#164E47] text-sm font-semibold text-white tabular-nums">
                  1
                </span>
                <div>
                  <h3 className="text-lg font-semibold text-[#1C2526]">{t('step1Title')}</h3>
                  <p className="mt-1 text-sm leading-relaxed text-[#4A5759]">{t('step1Desc')}</p>
                </div>
              </li>
              <li className="flex gap-5 py-6">
                <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#164E47] text-sm font-semibold text-white tabular-nums">
                  2
                </span>
                <div>
                  <h3 className="text-lg font-semibold text-[#1C2526]">{t('step2Title')}</h3>
                  <p className="mt-1 text-sm leading-relaxed text-[#4A5759]">{t('step2Desc')}</p>
                </div>
              </li>
              <li className="flex gap-5 py-6">
                <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#164E47] text-sm font-semibold text-white tabular-nums">
                  3
                </span>
                <div>
                  <h3 className="text-lg font-semibold text-[#1C2526]">{t('step3Title')}</h3>
                  <p className="mt-1 text-sm leading-relaxed text-[#4A5759]">{t('step3Desc')}</p>
                </div>
              </li>
            </ol>
          </div>
        </div>
      </section>

      {/* 5. Areas of Support Interactive Explorer */}
      <section aria-labelledby="topics-heading" className="border-t border-[#E2DDD4] bg-[#F1EFEA]/55 py-24 lg:py-32">
        <div className="mx-auto max-w-7xl px-4 sm:px-6">
          <Reveal>
            <TopicsExplorer />
          </Reveal>
        </div>
      </section>

      {/* 6. Flexible LKR Plans & Sponsored Access */}
      <section aria-labelledby="plans-heading" className="mx-auto max-w-7xl px-4 py-24 sm:px-6 lg:py-32">
        <Reveal>
          <div className="max-w-[65ch] space-y-3">
            <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[#164E47]">
              {t('plans.eyebrow')}
            </p>
            <h2
              id="plans-heading"
              className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl"
            >
              {t('plans.title')}
            </h2>
            <p className="text-base text-[#4A5759]">{t('plans.subtitle')}</p>
          </div>
        </Reveal>

        <div className="mt-12 grid gap-6 lg:grid-cols-2">
          <Reveal>
            <div className="rounded-[2rem] bg-[#164E47]/[0.05] p-2 ring-1 ring-[#164E47]/15 h-full">
              <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.5rem)] border border-[#E2DDD4] bg-white p-7 sm:p-9">
                <div className="space-y-4">
                  <span className="inline-flex rounded-full bg-[#164E47]/10 px-3 py-1 text-xs font-semibold text-[#164E47]">
                    {t('plans.personalBadge')}
                  </span>
                  <h3 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
                    {t('plans.personalTitle')}
                  </h3>
                  <p className="text-sm leading-relaxed text-[#4A5759]">{t('plans.personalDesc')}</p>
                  <ul className="space-y-2.5 pt-2 text-sm text-[#1C2526]">
                    <li className="flex items-start gap-2.5">
                      <CheckCircle className="mt-0.5 h-4 w-4 shrink-0 text-[#164E47]" weight="light" aria-hidden="true" />
                      <span>{t('plans.personalPoint1')}</span>
                    </li>
                    <li className="flex items-start gap-2.5">
                      <CheckCircle className="mt-0.5 h-4 w-4 shrink-0 text-[#164E47]" weight="light" aria-hidden="true" />
                      <span>{t('plans.personalPoint2')}</span>
                    </li>
                    <li className="flex items-start gap-2.5">
                      <CheckCircle className="mt-0.5 h-4 w-4 shrink-0 text-[#164E47]" weight="light" aria-hidden="true" />
                      <span>{t('plans.personalPoint3')}</span>
                    </li>
                  </ul>
                </div>
                <div className="pt-8">
                  <Link
                    href="/billing"
                    className="group inline-flex min-h-[46px] items-center gap-2.5 rounded-full bg-[#164E47] py-2 pl-5 pr-2 text-sm font-medium text-white transition-all duration-200 hover:bg-[#103D37] active:scale-[0.98]"
                  >
                    <span>{t('plans.personalCta')}</span>
                    <span className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-white/15 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5">
                      <ArrowUpRight className="h-3.5 w-3.5" weight="light" aria-hidden="true" />
                    </span>
                  </Link>
                </div>
              </div>
            </div>
          </Reveal>

          <Reveal delayMs={100}>
            <div className="rounded-[2rem] bg-[#B85D3B]/[0.05] p-2 ring-1 ring-[#B85D3B]/15 h-full">
              <div className="flex h-full flex-col justify-between rounded-[calc(2rem-0.5rem)] border border-[#E2DDD4] bg-[#F9F8F6] p-7 sm:p-9">
                <div className="space-y-4">
                  <span className="inline-flex rounded-full bg-[#B85D3B]/12 px-3 py-1 text-xs font-semibold text-[#8F4124]">
                    {t('plans.sponsoredBadge')}
                  </span>
                  <h3 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
                    {t('plans.sponsoredTitle')}
                  </h3>
                  <p className="text-sm leading-relaxed text-[#4A5759]">{t('plans.sponsoredDesc')}</p>
                  <ul className="space-y-2.5 pt-2 text-sm text-[#1C2526]">
                    <li className="flex items-start gap-2.5">
                      <CheckCircle className="mt-0.5 h-4 w-4 shrink-0 text-[#B85D3B]" weight="light" aria-hidden="true" />
                      <span>{t('plans.sponsoredPoint1')}</span>
                    </li>
                    <li className="flex items-start gap-2.5">
                      <CheckCircle className="mt-0.5 h-4 w-4 shrink-0 text-[#B85D3B]" weight="light" aria-hidden="true" />
                      <span>{t('plans.sponsoredPoint2')}</span>
                    </li>
                    <li className="flex items-start gap-2.5">
                      <CheckCircle className="mt-0.5 h-4 w-4 shrink-0 text-[#B85D3B]" weight="light" aria-hidden="true" />
                      <span>{t('plans.sponsoredPoint3')}</span>
                    </li>
                  </ul>
                </div>
                <div className="pt-8">
                  <Link
                    href="/enroll"
                    className="group inline-flex min-h-[46px] items-center gap-2.5 rounded-full border border-[#D6CFC2] bg-white py-2 pl-5 pr-2 text-sm font-medium text-[#1C2526] transition-all duration-200 hover:border-[#164E47] hover:bg-[#F1EFEA] active:scale-[0.98]"
                  >
                    <span>{t('plans.sponsoredCta')}</span>
                    <span className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-[#F1EFEA] text-[#1C2526] transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5">
                      <ArrowUpRight className="h-3.5 w-3.5" weight="light" aria-hidden="true" />
                    </span>
                  </Link>
                </div>
              </div>
            </div>
          </Reveal>
        </div>
      </section>

      {/* 7. Clinical Safety & PDPA 2027 Architecture */}
      <section aria-labelledby="pillars-heading" className="border-t border-[#E2DDD4] bg-[#F1EFEA]/75 py-24 lg:py-32">
        <div className="mx-auto grid max-w-7xl items-center gap-12 px-4 sm:px-6 lg:grid-cols-12">
          <div className="space-y-8 lg:col-span-7">
            <Reveal>
              <h2
                id="pillars-heading"
                className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl"
              >
                {t('pillarsTitle')}
              </h2>
            </Reveal>

            <div className="grid gap-5 sm:grid-cols-2">
              <Reveal>
                <div className="h-full rounded-2xl border border-[#E2DDD4] bg-white p-6">
                  <ShieldCheck className="h-6 w-6 text-[#164E47]" weight="light" aria-hidden="true" />
                  <h3 className="mt-4 text-lg font-semibold text-[#1C2526]">{t('pillar1Title')}</h3>
                  <p className="mt-2 text-sm leading-relaxed text-[#4A5759]">{t('pillar1Desc')}</p>
                </div>
              </Reveal>

              <Reveal delayMs={80}>
                <div className="h-full rounded-2xl border border-[#E2DDD4] bg-white p-6">
                  <LockKey className="h-6 w-6 text-[#164E47]" weight="light" aria-hidden="true" />
                  <h3 className="mt-4 text-lg font-semibold text-[#1C2526]">{t('pillar2Title')}</h3>
                  <p className="mt-2 text-sm leading-relaxed text-[#4A5759]">{t('pillar2Desc')}</p>
                </div>
              </Reveal>
            </div>

            <Reveal delayMs={140}>
              <div className="rounded-2xl border border-[#E2DDD4] bg-[#F9F8F6] p-6">
                <h3 className="text-base font-semibold text-[#1C2526]">{t('pillar3Title')}</h3>
                <p className="mt-1.5 text-sm leading-relaxed text-[#4A5759]">{t('pillar3Desc')}</p>
              </div>
            </Reveal>
          </div>

          <Reveal className="lg:col-span-5" delayMs={100}>
            <div className="rounded-[2rem] bg-[#164E47]/[0.05] p-2 ring-1 ring-[#164E47]/10">
              <Image
                src="/images/privacy-sanctuary.svg"
                alt={t('privacyImageAlt')}
                width={800}
                height={600}
                className="aspect-[4/3] w-full rounded-[calc(2rem-0.5rem)] object-cover"
              />
            </div>
          </Reveal>
        </div>
      </section>

      {/* 8. Frequently Asked Questions */}
      <section aria-labelledby="faq-heading" className="mx-auto max-w-4xl px-4 py-24 sm:px-6 lg:py-32">
        <Reveal>
          <div className="mb-10 space-y-3 text-center">
            <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[#164E47]">
              {t('faq.eyebrow')}
            </p>
            <h2
              id="faq-heading"
              className="text-3xl font-semibold tracking-tight text-[#1C2526] sm:text-4xl"
            >
              {t('faq.title')}
            </h2>
            <p className="mx-auto max-w-[58ch] text-base text-[#4A5759]">{t('faq.subtitle')}</p>
          </div>
          <FaqAccordion />
        </Reveal>
      </section>

      {/* 9. Calm Closing CTA Band */}
      <section className="mx-auto max-w-7xl px-4 pb-24 sm:px-6 lg:pb-32">
        <div className="rounded-[2rem] bg-[#164E47]/10 p-2 ring-1 ring-[#164E47]/15">
          <div className="rounded-[calc(2rem-0.5rem)] bg-[#164E47] px-6 py-14 text-center text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.14)] sm:px-12 lg:py-16">
            <h2 className="mx-auto max-w-2xl text-3xl font-semibold tracking-tight sm:text-4xl">
              {t('closingTitle')}
            </h2>
            <p className="mx-auto mt-4 max-w-xl text-base leading-relaxed text-white/85">
              {t('closingSubtitle')}
            </p>
            <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
              <Link
                href="/auth/signup"
                className="group inline-flex min-h-[50px] items-center gap-3 rounded-full bg-white py-2 pl-6 pr-2 text-sm font-medium text-[#164E47] transition-all duration-300 ease-[cubic-bezier(0.32,0.72,0,1)] hover:bg-[#F1EFEA] active:scale-[0.98]"
              >
                <span>{t('ctaPrimary')}</span>
                <span className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-[#164E47]/10 transition-transform duration-300 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:scale-105">
                  <ArrowUpRight className="h-4 w-4" weight="light" aria-hidden="true" />
                </span>
              </Link>
              <Link
                href="/privacy"
                className="inline-flex min-h-[50px] items-center rounded-full border border-white/30 px-6 py-2.5 text-sm font-medium text-white transition-colors hover:bg-white/10"
              >
                {t('closingSecondary')}
              </Link>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
