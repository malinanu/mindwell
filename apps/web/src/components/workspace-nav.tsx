'use client';

import { Link, usePathname } from '@/i18n/routing';
import { cn } from '@/lib/utils';

export interface WorkspaceNavItem {
  href: string;
  label: string;
}

export function WorkspaceNav({
  items,
  ariaLabel,
}: {
  items: WorkspaceNavItem[];
  ariaLabel: string;
}) {
  const pathname = usePathname();

  return (
    <nav
      aria-label={ariaLabel}
      className="mb-8 flex items-center gap-1.5 overflow-x-auto border-b border-[#E2DDD4] pb-3"
    >
      {items.map((item) => {
        const active = pathname === item.href;
        return (
          <Link
            key={item.href}
            href={item.href}
            aria-current={active ? 'page' : undefined}
            className={cn(
              'whitespace-nowrap rounded-full px-3.5 py-1.5 text-xs font-medium transition-colors',
              active
                ? 'bg-[#164E47] text-white'
                : 'border border-[#E2DDD4] bg-white text-[#4A5759] hover:border-[#164E47]/40 hover:text-[#1C2526]',
            )}
          >
            {item.label}
          </Link>
        );
      })}
    </nav>
  );
}
