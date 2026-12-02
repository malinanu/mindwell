import * as React from 'react';
import { cn } from '@/lib/utils';

interface EmptyStateProps {
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: React.ReactNode;
  className?: string;
}

export function EmptyState({ icon, title, description, action, className }: EmptyStateProps) {
  return (
    <div
      className={cn(
        'flex flex-col items-center justify-center rounded-2xl border border-dashed border-[#D6CFC2] bg-[#F1EFEA]/60 px-6 py-12 text-center',
        className,
      )}
    >
      {icon && (
        <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-2xl border border-[#E2DDD4] bg-white text-[#164E47]">
          {icon}
        </div>
      )}
      <p className="text-base font-medium text-[#1C2526]">{title}</p>
      {description && (
        <p className="mt-1.5 max-w-md text-sm text-[#4A5759]">{description}</p>
      )}
      {action && <div className="mt-5">{action}</div>}
    </div>
  );
}
