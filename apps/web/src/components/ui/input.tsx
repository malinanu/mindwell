import * as React from 'react';
import { cn } from '@/lib/utils';

export type InputProps = React.InputHTMLAttributes<HTMLInputElement>;

export const Input = React.forwardRef<HTMLInputElement, InputProps>(
  ({ className, type = 'text', ...props }, ref) => (
    <input
      ref={ref}
      type={type}
      className={cn(
        'min-h-[44px] w-full rounded-xl border border-[#D6CFC2] bg-[#F9F8F6] px-3.5 py-2.5 text-sm text-[#1C2526] placeholder:text-[#4A5759]/75 transition-colors duration-200 focus:border-[#164E47] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#164E47]/20 disabled:cursor-not-allowed disabled:opacity-50',
        className,
      )}
      {...props}
    />
  ),
);
Input.displayName = 'Input';
