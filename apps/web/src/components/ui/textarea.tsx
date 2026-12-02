import * as React from 'react';
import { cn } from '@/lib/utils';

export type TextareaProps = React.TextareaHTMLAttributes<HTMLTextAreaElement>;

export const Textarea = React.forwardRef<HTMLTextAreaElement, TextareaProps>(
  ({ className, ...props }, ref) => (
    <textarea
      ref={ref}
      className={cn(
        'w-full rounded-xl border border-[#D6CFC2] bg-[#F9F8F6] px-3.5 py-2.5 text-sm text-[#1C2526] placeholder:text-[#4A5759]/75 transition-colors duration-200 focus:border-[#164E47] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#164E47]/20 disabled:cursor-not-allowed disabled:opacity-50',
        className,
      )}
      {...props}
    />
  ),
);
Textarea.displayName = 'Textarea';
