import * as React from 'react';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const badgeVariants = cva(
  'inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium tracking-wide',
  {
    variants: {
      variant: {
        clinical: 'bg-[#164E47] text-white',
        nonClinical: 'border border-[#D6CFC2] bg-[#F1EFEA] text-[#1C2526]',
        neutral: 'border border-[#E2DDD4] bg-white text-[#4A5759]',
        accent: 'bg-[#B85D3B]/12 text-[#8F4124]',
        crisis: 'bg-[#9E2A2B]/12 text-[#9E2A2B]',
      },
    },
    defaultVariants: {
      variant: 'neutral',
    },
  },
);

export interface BadgeProps
  extends React.HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant }), className)} {...props} />;
}
