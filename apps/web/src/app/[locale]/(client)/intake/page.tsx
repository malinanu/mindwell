'use client';

import { useEffect, useState } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type Question = components['schemas']['IntakeQuestion'];

export default function IntakePage() {
  const t = useTranslations('Care');
  const locale = useLocale() as 'en' | 'si' | 'ta';
  const [version, setVersion] = useState(1);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [step, setStep] = useState(0);

  useEffect(() => {
    void (async () => {
      const { data } = await apiClient.GET('/intake/form', { params: { query: { locale } } });
      if (data) {
        setVersion(data.version);
        setQuestions(data.questions);
      }
    })();
  }, [locale]);

  async function submitIntake(submit: boolean) {
    await apiClient.POST('/intake/responses', {
      body: { version, submit, answers },
    });
  }

  const current = questions[step];

  return (
    <main className="mx-auto max-w-xl px-4 py-10">
      <Card className="border-[#e2ddd4] bg-white p-6 space-y-5">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{t('intakeTitle')}</h1>
        {current && (
          <div className="space-y-3">
            <p className="text-base font-medium text-[#1c2526]">{current.prompt}</p>
            <input
              type="text"
              aria-label={current.prompt}
              value={answers[current.id] ?? ''}
              onChange={(e) => setAnswers({ ...answers, [current.id]: e.target.value })}
              className="w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
          </div>
        )}
        <div className="flex flex-wrap gap-2">
          {step > 0 && (
            <Button variant="outline" onClick={() => setStep(step - 1)}>
              ←
            </Button>
          )}
          {step + 1 < questions.length && (
            <Button variant="outline" onClick={() => setStep(step + 1)}>
              →
            </Button>
          )}
          <Button variant="outline" onClick={() => submitIntake(false)}>
            {t('intakeSaveDraft')}
          </Button>
          <Button onClick={() => submitIntake(true)}>{t('intakeSubmit')}</Button>
        </div>
      </Card>
    </main>
  );
}
