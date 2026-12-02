'use client';

import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from 'react';
import {
  ArrowLeft,
  ArrowRight,
  Buildings,
  ChatCircleText,
  Check,
  CheckCircle,
  CloudRain,
  Compass,
  CreditCard,
  Ear,
  Eye,
  EyeSlash,
  FirstAid,
  GenderFemale,
  GenderMale,
  Globe,
  GraduationCap,
  HandsPraying,
  HandWaving,
  Heart,
  HeartBreak,
  HouseLine,
  Lightning,
  Lock,
  MoonStars,
  Path,
  Phone,
  PhoneCall,
  ShieldCheck,
  Smiley,
  SmileyMeh,
  SmileySad,
  Sparkle,
  Stethoscope,
  Sun,
  Target,
  User,
  Users,
  VideoCamera,
  WarningCircle,
  type Icon as PhosphorIcon,
} from '@phosphor-icons/react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { useLocale, useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { EmptyState } from '@/components/ui/empty-state';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';

type Question = components['schemas']['IntakeQuestion'];
type ConsentDoc = components['schemas']['ConsentDocument'];
type HelpLine = components['schemas']['HelpLine'];

const DRAFT_STORAGE_KEY = 'mw_onboarding_draft_v1';
const AUTO_ADVANCE_MS = 220;

const REQUIRED_CONSENT_KINDS = ['terms', 'privacy', 'telehealth', 'emergency_notice'] as const;

const FALLBACK_CRISIS_LINES: HelpLine[] = [
  { number: '1333', label: 'CCCline', description: '24/7 free & confidential' },
  { number: '1926', label: 'National Mental Health Helpline', description: 'Phone & SMS' },
  { number: '011 269 2909', label: 'Sri Lanka Sumithrayo', description: 'Emotional support' },
  { number: '1990', label: 'Suwa Seriya', description: 'Emergency ambulance' },
  { number: '119', label: 'Emergency Police', description: 'Immediate emergency' },
];

type ChapterId = 'path' | 'wellbeing' | 'preferences' | 'account';

const QUESTION_CHAPTER: Record<string, ChapterId> = {
  care_path: 'path',
  reason: 'path',
  prior_therapy: 'path',
  sleep: 'wellbeing',
  mood_baseline: 'wellbeing',
  therapy_style: 'wellbeing',
  self_harm: 'wellbeing',
  language: 'preferences',
  approach: 'preferences',
  modality: 'preferences',
  gender_pref: 'preferences',
  payment_route: 'preferences',
};

const OPTION_ICONS: Record<string, Record<string, PhosphorIcon>> = {
  care_path: {
    individual: User,
    couples: Users,
    young_adult: GraduationCap,
  },
  reason: {
    anxiety: Lightning,
    depression: CloudRain,
    stress: WarningCircle,
    relationships: Heart,
    grief: HeartBreak,
    family_support: HouseLine,
  },
  prior_therapy: {
    true: CheckCircle,
    false: Sparkle,
  },
  sleep: {
    good: Sun,
    fair: MoonStars,
    poor: CloudRain,
  },
  mood_baseline: {
    '1': SmileySad,
    '2': SmileySad,
    '3': SmileyMeh,
    '4': Smiley,
    '5': Sparkle,
  },
  therapy_style: {
    structured: Target,
    reflective: Compass,
    gentle_listener: Ear,
    practical: Path,
  },
  self_harm: {
    never: ShieldCheck,
    sometimes: WarningCircle,
    often: FirstAid,
    immediate_risk: PhoneCall,
  },
  language: {
    en: Globe,
    si: Globe,
    ta: Globe,
    any: Sparkle,
  },
  approach: {
    clinical: Stethoscope,
    eastern_religious: HandsPraying,
    coaching: Compass,
    any: Sparkle,
  },
  modality: {
    video: VideoCamera,
    voice: Phone,
    text: ChatCircleText,
    sign_language: HandWaving,
  },
  gender_pref: {
    no_preference: Users,
    female: GenderFemale,
    male: GenderMale,
  },
  payment_route: {
    self: CreditCard,
    employer: Buildings,
    sponsored: Heart,
  },
};

export interface ConversationalIntakeWizardProps {
  mode: 'get-started' | 'intake';
  initialPath?: string;
  onComplete?: () => void;
}

function normalizePathParam(raw?: string): string | undefined {
  if (!raw) return undefined;
  const cleaned = raw.trim().toLowerCase().replace(/-/g, '_');
  if (cleaned === 'individual' || cleaned === 'couples' || cleaned === 'young_adult') {
    return cleaned;
  }
  return undefined;
}

function readDraft(): Record<string, unknown> {
  if (typeof window === 'undefined') return {};
  try {
    const raw = window.sessionStorage.getItem(DRAFT_STORAGE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw) as unknown;
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
      ? (parsed as Record<string, unknown>)
      : {};
  } catch {
    return {};
  }
}

function writeDraft(answers: Record<string, unknown>) {
  if (typeof window === 'undefined') return;
  try {
    window.sessionStorage.setItem(DRAFT_STORAGE_KEY, JSON.stringify(answers));
  } catch {
    // Ignore storage quota errors in private browsing.
  }
}

function clearDraft() {
  if (typeof window === 'undefined') return;
  try {
    window.sessionStorage.removeItem(DRAFT_STORAGE_KEY);
  } catch {
    // Ignore storage errors.
  }
}

function getApiErrorMessage(err: unknown, fallback: string): string {
  if (err && typeof err === 'object' && 'error' in err) {
    const inner = (err as { error?: { message?: string } }).error;
    if (inner && typeof inner.message === 'string' && inner.message.trim() !== '') {
      return inner.message;
    }
  }
  return fallback;
}

export function ConversationalIntakeWizard({
  mode,
  initialPath,
  onComplete,
}: ConversationalIntakeWizardProps) {
  const t = useTranslations('Onboarding');
  const tCare = useTranslations('Care');
  const tAuth = useTranslations('Auth');
  const tCrisis = useTranslations('Crisis');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const shouldReduceMotion = useReducedMotion();

  const normalizedInitialPath = useMemo(() => normalizePathParam(initialPath), [initialPath]);

  const [version, setVersion] = useState(1);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [answers, setAnswers] = useState<Record<string, unknown>>(() => {
    const draft = mode === 'get-started' ? readDraft() : {};
    if (normalizedInitialPath) {
      return { ...draft, care_path: normalizedInitialPath };
    }
    return draft;
  });
  const [step, setStep] = useState(0);
  const [direction, setDirection] = useState<1 | -1>(1);
  const [loading, setLoading] = useState(true);
  const [statusMessage, setStatusMessage] = useState('');
  const [errorMessage, setErrorMessage] = useState('');

  // Crisis support card state (non-blocking)
  const [crisisLines, setCrisisLines] = useState<HelpLine[]>([]);
  const [crisisLoaded, setCrisisLoaded] = useState(false);

  // Stage 4 inline account & consent state (get-started mode)
  const [consentDocs, setConsentDocs] = useState<ConsentDoc[]>([]);
  const [consentsLoading, setConsentsLoading] = useState(false);
  const [acceptedConsentIds, setAcceptedConsentIds] = useState<Set<string>>(() => new Set());
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [dobYear, setDobYear] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const accountCreatedRef = useRef(false);
  const consentsAcceptedRef = useRef(false);
  const autoAdvanceTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (autoAdvanceTimerRef.current) {
        clearTimeout(autoAdvanceTimerRef.current);
      }
    };
  }, []);

  // Load intake schema (+ latest response in authenticated intake mode)
  useEffect(() => {
    let active = true;
    void (async () => {
      setLoading(true);
      try {
        const { data } = await apiClient.GET('/intake/form', { params: { query: { locale } } });
        if (!active) return;
        if (data) {
          setVersion(data.version);
          setQuestions(data.questions ?? []);
        }
        if (mode === 'intake') {
          try {
            const { data: latest } = await apiClient.GET('/intake/responses/latest');
            if (active && latest?.answers) {
              setAnswers((prev) => ({ ...latest.answers, ...prev }));
            }
          } catch {
            // No prior response or unreachable; continue cleanly.
          }
        }
      } catch {
        if (active) {
          setQuestions([]);
        }
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [locale, mode]);

  // Persist sessionStorage draft in get-started mode (zero third-party tracking)
  useEffect(() => {
    if (mode === 'get-started') {
      writeDraft(answers);
    }
  }, [answers, mode]);

  // Fetch Sri Lanka Crisis Support resources when self_harm is often or immediate_risk
  const selfHarmValue = typeof answers.self_harm === 'string' ? answers.self_harm : '';
  const showCrisisSupport = selfHarmValue === 'often' || selfHarmValue === 'immediate_risk';

  useEffect(() => {
    if (!showCrisisSupport || crisisLoaded) return;
    let active = true;
    void (async () => {
      try {
        const { data } = await apiClient.GET('/help/resources', { params: { query: { locale } } });
        if (!active) return;
        if (data?.lines && data.lines.length > 0) {
          setCrisisLines(data.lines);
        } else {
          setCrisisLines(FALLBACK_CRISIS_LINES);
        }
      } catch {
        if (active) setCrisisLines(FALLBACK_CRISIS_LINES);
      } finally {
        if (active) setCrisisLoaded(true);
      }
    })();
    return () => {
      active = false;
    };
  }, [showCrisisSupport, crisisLoaded, locale]);

  // Fetch consent documents in get-started mode
  useEffect(() => {
    if (mode !== 'get-started') return;
    let active = true;
    void (async () => {
      setConsentsLoading(true);
      try {
        const { data } = await apiClient.GET('/consents/documents', {
          params: { query: { locale } },
        });
        if (!active) return;
        const docs = (data?.documents ?? []).filter((d) =>
          (REQUIRED_CONSENT_KINDS as readonly string[]).includes(d.kind),
        );
        setConsentDocs(docs);
      } catch {
        if (active) setConsentDocs([]);
      } finally {
        if (active) setConsentsLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, [mode, locale]);

  const totalSteps = mode === 'get-started' ? questions.length + 1 : questions.length;
  const isAccountStep = mode === 'get-started' && questions.length > 0 && step === questions.length;
  const currentQuestion = !isAccountStep ? questions[step] : undefined;

  const chapters: ChapterId[] =
    mode === 'get-started'
      ? ['path', 'wellbeing', 'preferences', 'account']
      : ['path', 'wellbeing', 'preferences'];

  const activeChapter: ChapterId = isAccountStep
    ? 'account'
    : (currentQuestion ? QUESTION_CHAPTER[currentQuestion.id] ?? 'path' : 'path');
  const activeChapterIndex = Math.max(0, chapters.indexOf(activeChapter));

  const currentAnswer = currentQuestion ? answers[currentQuestion.id] : undefined;
  const hasCurrentAnswer =
    currentAnswer !== undefined && currentAnswer !== null && String(currentAnswer).trim() !== '';

  const goBack = useCallback(() => {
    if (autoAdvanceTimerRef.current) {
      clearTimeout(autoAdvanceTimerRef.current);
      autoAdvanceTimerRef.current = null;
    }
    setErrorMessage('');
    setStatusMessage('');
    if (step > 0) {
      setDirection(-1);
      setStep((s) => Math.max(0, s - 1));
    }
  }, [step]);

  const goNext = useCallback(() => {
    if (autoAdvanceTimerRef.current) {
      clearTimeout(autoAdvanceTimerRef.current);
      autoAdvanceTimerRef.current = null;
    }
    setErrorMessage('');
    setStatusMessage('');
    if (step + 1 < totalSteps) {
      setDirection(1);
      setStep((s) => Math.min(totalSteps - 1, s + 1));
    }
  }, [step, totalSteps]);

  // Keyboard Back / Enter navigation
  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      const target = e.target as HTMLElement | null;
      const isTextInput =
        target?.tagName === 'INPUT' ||
        target?.tagName === 'TEXTAREA' ||
        target?.tagName === 'SELECT';

      if (e.key === 'Enter' && !isAccountStep && !isTextInput && hasCurrentAnswer) {
        e.preventDefault();
        goNext();
      } else if (e.key === 'Escape' && step > 0 && !isTextInput) {
        e.preventDefault();
        goBack();
      }
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [goNext, goBack, hasCurrentAnswer, isAccountStep, step]);

  function handleOptionSelect(questionId: string, value: string | boolean) {
    if (autoAdvanceTimerRef.current) {
      clearTimeout(autoAdvanceTimerRef.current);
      autoAdvanceTimerRef.current = null;
    }
    setErrorMessage('');
    setStatusMessage('');
    setAnswers((prev) => ({ ...prev, [questionId]: value }));

    // Do not auto-advance when high-risk self_harm reveals the Sri Lanka Crisis Support card.
    const triggersCrisis =
      questionId === 'self_harm' && (value === 'often' || value === 'immediate_risk');
    if (triggersCrisis) {
      return;
    }

    if (step + 1 < totalSteps) {
      autoAdvanceTimerRef.current = setTimeout(() => {
        setDirection(1);
        setStep((s) => Math.min(totalSteps - 1, s + 1));
      }, AUTO_ADVANCE_MS);
    }
  }

  async function submitAuthenticatedIntake(submit: boolean) {
    setErrorMessage('');
    setStatusMessage('');
    setSubmitting(true);
    try {
      const { error } = await apiClient.POST('/intake/responses', {
        headers: { 'Accept-Language': locale },
        body: { version, submit, answers },
      });
      if (error) {
        setErrorMessage(getApiErrorMessage(error, tAuth('errorGeneric')));
        return;
      }
      if (submit) {
        clearDraft();
        setStatusMessage(tCare('intakeSubmitted'));
      } else {
        setStatusMessage(tCare('intakeDraftSaved'));
      }
    } catch {
      setErrorMessage(tAuth('errorServiceUnavailable'));
    } finally {
      setSubmitting(false);
    }
  }

  function toggleConsent(docId: string) {
    setAcceptedConsentIds((prev) => {
      const next = new Set(prev);
      if (next.has(docId)) {
        next.delete(docId);
      } else {
        next.add(docId);
      }
      return next;
    });
  }

  async function handleAccountAndIntakeSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMessage('');

    const trimmedEmail = email.trim();
    const trimmedPhone = phone.trim();
    if (!trimmedEmail && !trimmedPhone) {
      setErrorMessage(t('account.contactMissingError'));
      return;
    }

    const allConsentsChecked =
      consentDocs.length > 0 && consentDocs.every((d) => acceptedConsentIds.has(d.id));
    if (!allConsentsChecked) {
      setErrorMessage(t('account.consentMissingError'));
      return;
    }

    setSubmitting(true);
    try {
      if (!accountCreatedRef.current) {
        const { data: signupData, error: signupErr } = await apiClient.POST('/auth/signup', {
          body: {
            email: trimmedEmail || null,
            phone: trimmedPhone || null,
            password,
            dob_year: Number(dobYear),
            locale,
          },
        });
        if (signupErr || !signupData) {
          setErrorMessage(signupErr?.error?.message ?? tAuth('errorGeneric'));
          return;
        }
        accountCreatedRef.current = true;
      }

      if (!consentsAcceptedRef.current) {
        const { error: consentErr } = await apiClient.POST('/consents', {
          body: { document_ids: Array.from(acceptedConsentIds) },
        });
        if (consentErr) {
          setErrorMessage(getApiErrorMessage(consentErr, tAuth('errorGeneric')));
          return;
        }
        consentsAcceptedRef.current = true;
      }

      const { error: intakeErr } = await apiClient.POST('/intake/responses', {
        headers: { 'Accept-Language': locale },
        body: { version, submit: true, answers },
      });
      if (intakeErr) {
        setErrorMessage(getApiErrorMessage(intakeErr, tAuth('errorGeneric')));
        return;
      }

      clearDraft();
      onComplete?.();
    } catch {
      setErrorMessage(tAuth('errorServiceUnavailable'));
    } finally {
      setSubmitting(false);
    }
  }

  function getOptionCopy(questionId: string, optionKey: string): { title: string; subtitle: string } {
    const key = `${questionId}.${optionKey}`;
    try {
      const title = t(`options.${key}.title` as never);
      const subtitle = t(`options.${key}.subtitle` as never);
      return { title, subtitle };
    } catch {
      return { title: optionKey, subtitle: '' };
    }
  }

  const progressPct = totalSteps > 0 ? Math.round(((step + 1) / totalSteps) * 100) : 0;

  const slideVariants = shouldReduceMotion
    ? {
        enter: { opacity: 1, x: 0 },
        center: { opacity: 1, x: 0 },
        exit: { opacity: 1, x: 0 },
      }
    : {
        enter: (dir: number) => ({ opacity: 0, x: dir > 0 ? 18 : -18 }),
        center: { opacity: 1, x: 0 },
        exit: (dir: number) => ({ opacity: 0, x: dir > 0 ? -18 : 18 }),
      };

  const renderQuestionOptions = (q: Question) => {
    const optionsList: Array<{ key: string; value: string | boolean }> =
      q.kind === 'boolean'
        ? [
            { key: 'true', value: true },
            { key: 'false', value: false },
          ]
        : (q.options ?? []).map((opt) => ({ key: opt, value: opt }));

    if (optionsList.length === 0) {
      return (
        <Input
          id={`intake-q-${q.id}`}
          type="text"
          aria-label={q.prompt}
          value={typeof currentAnswer === 'string' ? currentAnswer : ''}
          onChange={(e) => setAnswers((prev) => ({ ...prev, [q.id]: e.target.value }))}
        />
      );
    }

    const isScale = q.kind === 'scale';
    return (
      <div
        role="radiogroup"
        aria-label={q.prompt}
        className={cn(
          'grid gap-3',
          isScale ? 'grid-cols-1 sm:grid-cols-5' : optionsList.length <= 3 ? 'grid-cols-1' : 'grid-cols-1 sm:grid-cols-2',
        )}
      >
        {optionsList.map(({ key, value }) => {
          const isSelected = currentAnswer === value || String(currentAnswer) === String(value);
          const IconComp = OPTION_ICONS[q.id]?.[key] ?? Sparkle;
          const { title, subtitle } = getOptionCopy(q.id, key);
          return (
            <button
              key={key}
              type="button"
              role="radio"
              aria-checked={isSelected}
              onClick={() => handleOptionSelect(q.id, value)}
              className={cn(
                'group relative flex items-start gap-3.5 rounded-2xl border p-4 text-left transition-all duration-200 ease-[cubic-bezier(0.32,0.72,0,1)] active:scale-[0.98] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] cursor-pointer',
                isScale && 'sm:flex-col sm:items-center sm:text-center',
                isSelected
                  ? 'border-[#164E47] bg-[#164E47]/[0.06] shadow-[0_10px_24px_-14px_rgba(22,78,71,0.35)]'
                  : 'border-[#E2DDD4] bg-white hover:border-[#164E47]/45 hover:bg-[#FAF9F6]',
              )}
            >
              <span
                className={cn(
                  'flex h-10 w-10 shrink-0 items-center justify-center rounded-xl transition-colors',
                  isSelected
                    ? 'bg-[#164E47] text-white'
                    : 'bg-[#F1EFEA] text-[#164E47] group-hover:bg-[#164E47]/15',
                )}
              >
                <IconComp className="h-5 w-5" weight="light" aria-hidden="true" />
              </span>
              <span className="min-w-0 flex-1 space-y-0.5">
                <span className="block text-sm font-semibold text-[#1C2526]">{title}</span>
                {subtitle ? (
                  <span className="block text-xs leading-relaxed text-[#4A5759]">{subtitle}</span>
                ) : null}
              </span>
              {!isScale && (
                <span
                  className={cn(
                    'mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full border transition-colors',
                    isSelected
                      ? 'border-[#164E47] bg-[#164E47] text-white'
                      : 'border-[#D6CFC2] bg-white',
                  )}
                  aria-hidden="true"
                >
                  {isSelected && <Check className="h-3 w-3" weight="bold" />}
                </span>
              )}
            </button>
          );
        })}
      </div>
    );
  };

  const linesToShow = crisisLines.length > 0 ? crisisLines : FALLBACK_CRISIS_LINES;

  return (
    <div className="mx-auto max-w-2xl space-y-5">
      {/* Header & Chapter Progress */}
      <div className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-[0.14em] text-[#164E47]">
            <Lock className="h-3.5 w-3.5" weight="light" aria-hidden="true" />
            <span>{t('eyebrow')}</span>
          </span>
          <span className="text-xs text-[#4A5759]">{t('privacyNote')}</span>
        </div>

        <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526] sm:text-3xl">
          {mode === 'intake' ? tCare('intakeTitle') : t('title')}
        </h1>
        <p className="text-sm text-[#4A5759]">{t('subtitle')}</p>

        {totalSteps > 0 && (
          <div className="space-y-2 pt-1">
            <div className="flex items-center justify-between text-xs font-medium text-[#4A5759]">
              <span>
                {t('chapterProgress', {
                  current: activeChapterIndex + 1,
                  total: chapters.length,
                })}{' '}
                · <span className="text-[#1C2526]">{t(`chapters.${activeChapter}`)}</span>
              </span>
              <span className="tabular-nums">
                {t('stepCounter', { step: step + 1, total: totalSteps })}
              </span>
            </div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-[#E2DDD4]">
              <div
                className="h-full rounded-full bg-[#164E47] transition-all duration-300"
                style={{ width: `${progressPct}%` }}
              />
            </div>
          </div>
        )}
      </div>

      {/* Main Conversational Card */}
      <Card variant="bezel" className="overflow-hidden">
        {loading ? (
          <div className="space-y-4">
            <Skeleton className="h-6 w-3/4" />
            <div className="grid gap-3 sm:grid-cols-2">
              <Skeleton className="h-20 w-full rounded-2xl" />
              <Skeleton className="h-20 w-full rounded-2xl" />
              <Skeleton className="h-20 w-full rounded-2xl" />
              <Skeleton className="h-20 w-full rounded-2xl" />
            </div>
          </div>
        ) : questions.length === 0 ? (
          <EmptyState
            icon={<Compass className="h-5 w-5" weight="light" aria-hidden="true" />}
            title={tCare('intakeEmpty')}
          />
        ) : (
          <AnimatePresence mode="wait" custom={direction}>
            <motion.div
              key={isAccountStep ? 'account-step' : currentQuestion?.id ?? step}
              custom={direction}
              variants={slideVariants}
              initial="enter"
              animate="center"
              exit="exit"
              transition={{ duration: shouldReduceMotion ? 0 : 0.2 }}
              className="space-y-6"
            >
              {isAccountStep ? (
                <form onSubmit={handleAccountAndIntakeSubmit} className="space-y-5">
                  <div className="space-y-1">
                    <h2 className="text-xl font-semibold text-[#1C2526]">
                      {t('account.heading')}
                    </h2>
                    <p className="text-sm text-[#4A5759]">{t('account.subheading')}</p>
                  </div>

                  <div className="space-y-1.5">
                    <label htmlFor="wizard-email" className="block text-sm font-medium text-[#1C2526]">
                      {tAuth('emailLabel')}
                    </label>
                    <Input
                      id="wizard-email"
                      type="email"
                      autoComplete="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                    />
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                      <label htmlFor="wizard-phone" className="block text-sm font-medium text-[#1C2526]">
                        {tAuth('phoneLabel')}
                      </label>
                      <Input
                        id="wizard-phone"
                        type="tel"
                        autoComplete="tel"
                        placeholder="+94771234567"
                        value={phone}
                        onChange={(e) => setPhone(e.target.value)}
                      />
                    </div>
                    <div className="space-y-1.5">
                      <label htmlFor="wizard-dob" className="block text-sm font-medium text-[#1C2526]">
                        {tAuth('dobYearLabel')}
                      </label>
                      <Input
                        id="wizard-dob"
                        type="number"
                        required
                        min={1901}
                        max={2026}
                        value={dobYear}
                        onChange={(e) => setDobYear(e.target.value)}
                        className="tabular-nums"
                      />
                    </div>
                  </div>

                  <div className="space-y-1.5">
                    <label htmlFor="wizard-password" className="block text-sm font-medium text-[#1C2526]">
                      {tAuth('passwordLabel')}
                    </label>
                    <div className="relative">
                      <Input
                        id="wizard-password"
                        type={showPassword ? 'text' : 'password'}
                        required
                        minLength={10}
                        autoComplete="new-password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        className="pr-11"
                      />
                      <button
                        type="button"
                        onClick={() => setShowPassword((p) => !p)}
                        aria-label={showPassword ? tAuth('hidePassword') : tAuth('showPassword')}
                        className="absolute right-1.5 top-1/2 inline-flex min-h-[36px] min-w-[36px] -translate-y-1/2 items-center justify-center rounded-lg text-[#4A5759] hover:bg-[#F1EFEA] hover:text-[#1C2526] cursor-pointer"
                      >
                        {showPassword ? (
                          <EyeSlash className="h-4 w-4" weight="light" aria-hidden="true" />
                        ) : (
                          <Eye className="h-4 w-4" weight="light" aria-hidden="true" />
                        )}
                      </button>
                    </div>
                    <p className="text-xs text-[#4A5759]">{tAuth('passwordHint')}</p>
                  </div>

                  {/* Unchecked PDPA & Informed Consent Checkboxes */}
                  <div className="space-y-3 rounded-2xl border border-[#E2DDD4] bg-[#FAF9F6] p-4">
                    <h3 className="text-sm font-semibold text-[#1C2526]">
                      {t('account.consentsHeading')}
                    </h3>
                    {consentsLoading ? (
                      <p className="text-xs text-[#4A5759]">{t('account.consentsLoading')}</p>
                    ) : consentDocs.length === 0 ? (
                      <p className="text-xs text-[#9E2A2B]">{t('account.consentsEmpty')}</p>
                    ) : (
                      <div className="space-y-2.5">
                        {consentDocs.map((doc) => {
                          const checked = acceptedConsentIds.has(doc.id);
                          return (
                            <label
                              key={doc.id}
                              className="flex cursor-pointer items-start gap-3 rounded-xl border border-[#E2DDD4] bg-white p-3 text-left transition-colors hover:border-[#164E47]/40"
                            >
                              <input
                                type="checkbox"
                                checked={checked}
                                onChange={() => toggleConsent(doc.id)}
                                className="mt-1 h-4 w-4 rounded border-[#D6CFC2] text-[#164E47] focus:ring-[#164E47]"
                              />
                              <span className="space-y-0.5">
                                <span className="block text-sm font-medium text-[#1C2526]">
                                  {doc.title}
                                </span>
                                <span className="block text-xs leading-relaxed text-[#4A5759]">
                                  {doc.body_md}
                                </span>
                              </span>
                            </label>
                          );
                        })}
                      </div>
                    )}
                  </div>

                  {errorMessage && (
                    <p
                      role="alert"
                      className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]"
                    >
                      {errorMessage}
                    </p>
                  )}

                  <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[#E2DDD4] pt-4">
                    <Button type="button" variant="outline" onClick={goBack}>
                      <ArrowLeft className="h-4 w-4" weight="light" aria-hidden="true" />
                      <span>{t('back')}</span>
                    </Button>
                    <Button type="submit" disabled={submitting} className="rounded-full px-6">
                      {submitting ? t('account.submitting') : t('account.submitAndMatch')}
                    </Button>
                  </div>

                  <p className="text-center text-xs text-[#4A5759]">
                    <Link href="/auth/login" className="font-medium text-[#164E47] hover:underline">
                      {t('account.alreadyHaveAccount')}
                    </Link>
                  </p>
                </form>
              ) : currentQuestion ? (
                <div className="space-y-5">
                  <h2 className="text-xl font-semibold leading-snug text-[#1C2526]">
                    {currentQuestion.prompt}
                  </h2>

                  {renderQuestionOptions(currentQuestion)}

                  {/* Non-blocking Sri Lanka Crisis Support Card */}
                  {currentQuestion.id === 'self_harm' && showCrisisSupport && (
                    <div
                      role="region"
                      aria-label={t('crisisCard.title')}
                      className="space-y-3 rounded-2xl border border-[#9E2A2B]/30 bg-[#9E2A2B]/[0.05] p-4"
                    >
                      <div className="flex items-start gap-2.5">
                        <FirstAid className="mt-0.5 h-5 w-5 shrink-0 text-[#9E2A2B]" weight="light" aria-hidden="true" />
                        <div className="space-y-1">
                          <h3 className="text-sm font-semibold text-[#9E2A2B]">
                            {t('crisisCard.title')}
                          </h3>
                          <p className="text-xs leading-relaxed text-[#1C2526]">
                            {t('crisisCard.body')}
                          </p>
                        </div>
                      </div>
                      <ul className="grid gap-2 sm:grid-cols-2">
                        {linesToShow.map((line) => (
                          <li key={line.number}>
                            <a
                              href={`tel:${line.number.replace(/\s+/g, '')}`}
                              className="flex items-center justify-between gap-2 rounded-xl border border-[#9E2A2B]/20 bg-white px-3 py-2 text-xs font-medium text-[#1C2526] hover:border-[#9E2A2B]"
                            >
                              <span>
                                <strong className="text-[#9E2A2B]">{line.number}</strong> · {line.label}
                              </span>
                              <PhoneCall className="h-3.5 w-3.5 shrink-0 text-[#9E2A2B]" weight="light" aria-hidden="true" />
                            </a>
                          </li>
                        ))}
                      </ul>
                      <p className="text-xs text-[#4A5759]">
                        {tCrisis('notice')} {t('crisisCard.continueNote')}
                      </p>
                    </div>
                  )}

                  {statusMessage && (
                    <p
                      role="status"
                      className="flex items-center gap-2 rounded-xl border border-[#164E47]/20 bg-[#164E47]/8 px-3.5 py-2.5 text-sm font-medium text-[#164E47]"
                    >
                      <CheckCircle className="h-4 w-4 shrink-0" weight="light" aria-hidden="true" />
                      <span>{statusMessage}</span>
                    </p>
                  )}

                  {errorMessage && (
                    <p
                      role="alert"
                      className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]"
                    >
                      {errorMessage}
                    </p>
                  )}

                  <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[#E2DDD4] pt-4">
                    <div className="flex items-center gap-2">
                      {step > 0 && (
                        <Button type="button" variant="outline" onClick={goBack}>
                          <ArrowLeft className="h-4 w-4" weight="light" aria-hidden="true" />
                          <span>{t('back')}</span>
                        </Button>
                      )}
                      {step + 1 < totalSteps && (
                        <Button
                          type="button"
                          variant={hasCurrentAnswer ? 'default' : 'outline'}
                          onClick={goNext}
                          className={hasCurrentAnswer ? 'rounded-full' : ''}
                        >
                          <span>{t('continue')}</span>
                          <ArrowRight className="h-4 w-4" weight="light" aria-hidden="true" />
                        </Button>
                      )}
                    </div>

                    {mode === 'intake' && (
                      <div className="flex flex-wrap gap-2">
                        <Button
                          type="button"
                          variant="secondary"
                          disabled={submitting}
                          onClick={() => submitAuthenticatedIntake(false)}
                        >
                          {tCare('intakeSaveDraft')}
                        </Button>
                        <Button
                          type="button"
                          className="rounded-full"
                          disabled={submitting}
                          onClick={() => submitAuthenticatedIntake(true)}
                        >
                          {tCare('intakeSubmit')}
                        </Button>
                      </div>
                    )}
                  </div>
                </div>
              ) : null}
            </motion.div>
          </AnimatePresence>
        )}
      </Card>
    </div>
  );
}
