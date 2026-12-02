'use client';

import { useRouter } from '@/i18n/routing';
import { ConversationalIntakeWizard } from '@/components/onboarding/conversational-intake-wizard';

export function GetStartedClient({ initialPath }: { initialPath?: string }) {
  const router = useRouter();
  return (
    <ConversationalIntakeWizard
      mode="get-started"
      initialPath={initialPath}
      onComplete={() => router.push('/matching')}
    />
  );
}
