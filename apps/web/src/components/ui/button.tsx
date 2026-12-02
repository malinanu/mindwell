import * as React from 'react';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const buttonVariants = cva(
  'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#1d5b54] focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 min-h-[44px] px-4 py-2 cursor-pointer',
  {
    variants: {
      variant: {
        default: 'bg-[#1d5b54] text-white hover:bg-[#164741]',
        secondary: 'bg-[#f2efe9] text-[#1c2526] border border-[#e2ddd4] hover:bg-[#e7e2d8]',
        outline: 'border border-[#e2ddd4] bg-white text-[#1c2526] hover:bg-[#f2efe9]',
        crisis: 'bg-[#9e2a2b] text-white hover:bg-[#7d2021]',
        ghost: 'text-[#1c2526] hover:bg-[#f2efe9]',
      },
      size: {
        default: 'min-h-[44px] px-4 py-2',
        sm: 'min-h-[36px] px-3 text-xs',
        lg: 'min-h-[48px] px-6 text-base',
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
