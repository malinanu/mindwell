import * as React from 'react';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const buttonVariants = cva(
  'group inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-xl text-sm font-medium transition-all duration-200 ease-[cubic-bezier(0.32,0.72,0,1)] active:scale-[0.98] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] focus-visible:ring-offset-2 focus-visible:ring-offset-[#F9F8F6] disabled:pointer-events-none disabled:opacity-50 cursor-pointer',
  {
    variants: {
      variant: {
        default:
          'bg-[#164E47] text-white shadow-[0_2px_10px_-3px_rgba(22,78,71,0.35)] hover:bg-[#103D37]',
        secondary:
          'border border-[#E2DDD4] bg-[#F1EFEA] text-[#1C2526] hover:bg-[#E7E2D8]',
        outline:
          'border border-[#D6CFC2] bg-white text-[#1C2526] hover:border-[#164E47]/40 hover:bg-[#F1EFEA]/60',
        crisis:
          'bg-[#9E2A2B] text-white shadow-[0_2px_10px_-3px_rgba(158,42,43,0.35)] hover:bg-[#7D2021] focus-visible:ring-[#9E2A2B]',
        ghost: 'text-[#1C2526] hover:bg-[#F1EFEA]',
        pill: 'rounded-full bg-[#164E47] text-white shadow-[0_4px_14px_-4px_rgba(22,78,71,0.4)] hover:bg-[#103D37]',
        'pill-outline':
          'rounded-full border border-[#D6CFC2] bg-white/80 text-[#1C2526] hover:border-[#164E47] hover:bg-[#F1EFEA]',
      },
      size: {
        default: 'min-h-[44px] px-5 py-2.5',
        sm: 'min-h-[36px] px-3.5 text-xs',
        lg: 'min-h-[48px] px-6 py-3 text-base',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
);

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {}

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant, size, ...props }, ref) => (
    <button
      ref={ref}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  ),
);
Button.displayName = 'Button';
