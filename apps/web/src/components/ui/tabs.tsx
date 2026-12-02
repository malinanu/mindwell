import * as React from 'react';
import { cn } from '@/lib/utils';

export interface TabOption<T extends string> {
  id: T;
  label: string;
}

interface TabsProps<T extends string> {
  options: TabOption<T>[];
  value: T;
  onChange: (value: T) => void;
  ariaLabel: string;
  className?: string;
}

export function Tabs<T extends string>({
  options,
  value,
  onChange,
  ariaLabel,
  className,
}: TabsProps<T>) {
  return (
    <div
      role="tablist"
      aria-label={ariaLabel}
      className={cn(
        'inline-flex flex-wrap items-center gap-1 rounded-2xl border border-[#E2DDD4] bg-[#F1EFEA] p-1',
        className,
      )}
    >
      {options.map((opt) => {
        const active = value === opt.id;
        return (
          <button
            key={opt.id}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(opt.id)}
            className={cn(
              'min-h-[40px] rounded-xl px-4 py-2 text-sm font-medium transition-all duration-200 ease-[cubic-bezier(0.32,0.72,0,1)] cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47]',
              active
                ? 'bg-white text-[#1C2526] shadow-[0_2px_8px_-2px_rgba(22,78,71,0.12)]'
                : 'text-[#4A5759] hover:text-[#1C2526]',
            )}
          >
            {opt.label}
          </button>
        );
      })}
    </div>
  );
}
