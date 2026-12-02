import * as React from 'react';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const cardVariants = cva('text-[#1C2526] transition-colors duration-200', {
  variants: {
    variant: {
      default: 'rounded-2xl border border-[#E2DDD4] bg-white p-6',
      surface: 'rounded-2xl border border-[#E2DDD4] bg-[#F1EFEA] p-6',
      elevated:
        'rounded-2xl border border-[#E2DDD4]/80 bg-white p-6 shadow-[0_12px_36px_-16px_rgba(22,78,71,0.12)]',
      bezel:
        'rounded-[2rem] bg-[#164E47]/[0.04] p-1.5 ring-1 ring-[#164E47]/10',
    },
  },
  defaultVariants: {
    variant: 'default',
  },
});

export interface CardProps
  extends React.HTMLAttributes<HTMLDivElement>,
    VariantProps<typeof cardVariants> {}

export function Card({ className, variant, children, ...props }: CardProps) {
  if (variant === 'bezel') {
    return (
      <div className={cn(cardVariants({ variant }), className)} {...props}>
        <div className="h-full rounded-[calc(2rem-0.375rem)] border border-[#E2DDD4]/90 bg-white p-6 shadow-[inset_0_1px_0_rgba(255,255,255,0.9)]">
          {children}
        </div>
      </div>
    );
  }

  return (
    <div className={cn(cardVariants({ variant }), className)} {...props}>
      {children}
    </div>
  );
}

export function CardTitle({ className, ...props }: React.HTMLAttributes<HTMLHeadingElement>) {
  return (
    <h3
      className={cn('text-lg font-semibold tracking-tight text-[#1C2526]', className)}
      {...props}
    />
  );
}

export function CardDescription({
  className,
  ...props
}: React.HTMLAttributes<HTMLParagraphElement>) {
  return <p className={cn('mt-2 text-sm leading-relaxed text-[#4A5759]', className)} {...props} />;
}
