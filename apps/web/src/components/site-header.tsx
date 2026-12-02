'use client';

import { useEffect, useRef, useState } from 'react';
import { ArrowUpRight, ChevronDown, Menu, X } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link, usePathname } from '@/i18n/routing';
import { LanguageSwitcher } from '@/components/language-switcher';
import { cn } from '@/lib/utils';

export function SiteHeader() {
  const t = useTranslations('Common');
  const pathname = usePathname();
  const [mobileOpen, setMobileOpen] = useState(false);
  const [workspacesOpen, setWorkspacesOpen] = useState(false);
  const workspacesRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setMobileOpen(false);
    setWorkspacesOpen(false);
  }, [pathname]);

  useEffect(() => {
    if (!mobileOpen && !workspacesOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setMobileOpen(false);
        setWorkspacesOpen(false);
      }
    };
    const onPointerDown = (e: MouseEvent) => {
      if (
        workspacesOpen &&
        workspacesRef.current &&
        !workspacesRef.current.contains(e.target as Node)
      ) {
        setWorkspacesOpen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    window.addEventListener('mousedown', onPointerDown);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
      window.removeEventListener('mousedown', onPointerDown);
    };
  }, [mobileOpen, workspacesOpen]);

  const publicLinks = [
    { href: '/practitioners', label: t('nav.practitioners') },
    { href: '/articles', label: t('nav.resources') },
    { href: '/privacy', label: t('nav.privacy') },
  ] as const;

  const workspaceLinks = [
    { href: '/dashboard', label: t('nav.client') },
    { href: '/portal', label: t('nav.practitioner') },
    { href: '/console', label: t('nav.admin') },
  ] as const;

  const isActive = (href: string) =>
    href === '/' ? pathname === '/' : pathname === href || pathname.startsWith(`${href}/`);

  return (
    <header className="sticky top-0 z-30 border-b border-[#E2DDD4]/90 bg-[#F9F8F6]/90 backdrop-blur-md">
      <div className="mx-auto flex h-[72px] max-w-7xl items-center justify-between gap-2 px-4 sm:px-5 2xl:gap-3 2xl:px-6">
        <Link
          href="/"
          className="flex shrink-0 items-center gap-2 whitespace-nowrap rounded-xl text-[#1C2526] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] 2xl:gap-2.5"
        >
          <span
            className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-[#164E47] text-white shadow-[0_2px_8px_-2px_rgba(22,78,71,0.35)] 2xl:h-9 2xl:w-9"
            aria-hidden="true"
          >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none">
              <path
                d="M6 19V11.5C6 8.186 8.686 5.5 12 5.5C15.314 5.5 18 8.186 18 11.5V19"
                stroke="#F9F8F6"
                strokeWidth="1.75"
                strokeLinecap="round"
              />
              <path
                d="M12 18C12 14.5 10 12.2 8 11.5C10 11.5 12 12.6 12 15.3C12 12.6 14 11.5 16 11.5C14 12.2 12 14.5 12 18Z"
                fill="#B85D3B"
              />
            </svg>
          </span>
          <span className="text-[15px] font-semibold tracking-tight 2xl:text-base">{t('brand')}</span>
        </Link>

        <nav
          className="hidden xl:flex shrink-0 items-center gap-0.5 2xl:gap-1"
          aria-label={t('nav.primaryAria')}
        >
          {publicLinks.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              aria-current={isActive(item.href) ? 'page' : undefined}
              className={cn(
                'whitespace-nowrap rounded-full px-2 py-2 text-[13px] font-medium transition-colors 2xl:px-3 2xl:text-sm',
                isActive(item.href)
                  ? 'bg-[#F1EFEA] text-[#164E47]'
                  : 'text-[#4A5759] hover:bg-[#F1EFEA]/70 hover:text-[#1C2526]',
              )}
            >
              {item.label}
            </Link>
          ))}

          <span className="mx-0.5 h-4 w-px shrink-0 bg-[#E2DDD4] 2xl:mx-1" aria-hidden="true" />

          <div ref={workspacesRef} className="relative">
            <button
              type="button"
              onClick={() => setWorkspacesOpen((prev) => !prev)}
              aria-expanded={workspacesOpen}
              aria-haspopup="menu"
              aria-controls="desktop-workspaces-menu"
              className={cn(
                'inline-flex items-center gap-1 whitespace-nowrap rounded-full px-2 py-2 text-[13px] font-medium transition-colors cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#164E47] 2xl:px-3 2xl:text-sm',
                workspaceLinks.some((w) => isActive(w.href)) || workspacesOpen
                  ? 'bg-[#164E47]/10 text-[#164E47]'
                  : 'text-[#4A5759] hover:bg-[#F1EFEA]/70 hover:text-[#1C2526]',
              )}
            >
              <span>{t('nav.workspacesLabel')}</span>
              <ChevronDown
                className={cn(
                  'h-3.5 w-3.5 transition-transform duration-150',
                  workspacesOpen && 'rotate-180',
                )}
                strokeWidth={1.75}
                aria-hidden="true"
              />
            </button>

            {workspacesOpen && (
              <div
                id="desktop-workspaces-menu"
                role="menu"
                aria-label={t('nav.workspacesLabel')}
                className="absolute left-0 top-full z-40 mt-2 w-56 rounded-2xl border border-[#E2DDD4] bg-[#F9F8F6] p-1.5 shadow-[0_12px_32px_-8px_rgba(28,37,38,0.14)]"
              >
                {workspaceLinks.map((item) => (
                  <Link
                    key={item.href}
                    href={item.href}
                    role="menuitem"
                    onClick={() => setWorkspacesOpen(false)}
                    aria-current={isActive(item.href) ? 'page' : undefined}
                    className={cn(
                      'block whitespace-nowrap rounded-xl px-3.5 py-2 text-sm font-medium transition-colors',
                      isActive(item.href)
                        ? 'bg-[#164E47]/10 text-[#164E47]'
                        : 'text-[#1C2526] hover:bg-[#F1EFEA]',
                    )}
                  >
                    {item.label}
                  </Link>
                ))}
              </div>
            )}
          </div>
        </nav>

        <div className="hidden xl:flex shrink-0 items-center gap-1.5 2xl:gap-3">
          <LanguageSwitcher />
          <Link
            href="/auth/login"
            className="whitespace-nowrap rounded-full px-2 py-2 text-[13px] font-medium text-[#1C2526] transition-colors hover:bg-[#F1EFEA] 2xl:px-3 2xl:text-sm"
          >
            {t('nav.signIn')}
          </Link>
          <Link
            href="/auth/signup"
            className="group inline-flex min-h-[40px] shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full bg-[#164E47] pl-3 pr-1.5 py-1.5 text-[13px] font-medium text-white shadow-[0_4px_14px_-4px_rgba(22,78,71,0.4)] transition-all duration-200 ease-[cubic-bezier(0.32,0.72,0,1)] hover:bg-[#103D37] active:scale-[0.98] 2xl:min-h-[42px] 2xl:gap-2 2xl:pl-3.5 2xl:text-sm"
          >
            <span>{t('nav.getStarted')}</span>
            <span className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-white/15 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 2xl:h-7 2xl:w-7">
              <ArrowUpRight className="h-3.5 w-3.5" strokeWidth={1.5} aria-hidden="true" />
            </span>
          </Link>
        </div>

        <div className="flex shrink-0 items-center gap-2 xl:hidden">
          <LanguageSwitcher />
          <button
            type="button"
            onClick={() => setMobileOpen((prev) => !prev)}
            aria-expanded={mobileOpen}
            aria-controls="mobile-nav-drawer"
            aria-label={mobileOpen ? t('nav.closeMenu') : t('nav.openMenu')}
            className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-xl border border-[#E2DDD4] bg-white text-[#1C2526] transition-colors hover:bg-[#F1EFEA] cursor-pointer"
          >
            {mobileOpen ? (
              <X className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
            ) : (
              <Menu className="h-5 w-5" strokeWidth={1.5} aria-hidden="true" />
            )}
          </button>
        </div>
      </div>

      {mobileOpen && (
        <div
          id="mobile-nav-drawer"
          className="border-t border-[#E2DDD4] bg-[#F9F8F6] px-4 py-5 xl:hidden"
        >
          <nav className="space-y-4" aria-label={t('nav.mobileAria')}>
            <div className="space-y-1">
              {publicLinks.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMobileOpen(false)}
                  className={cn(
                    'block rounded-xl px-3.5 py-2.5 text-base font-medium',
                    isActive(item.href)
                      ? 'bg-[#F1EFEA] text-[#164E47]'
                      : 'text-[#1C2526] hover:bg-[#F1EFEA]',
                  )}
                >
                  {item.label}
                </Link>
              ))}
            </div>

            <div className="border-t border-[#E2DDD4] pt-3">
              <p className="px-3.5 pb-1.5 text-xs font-medium uppercase tracking-wider text-[#4A5759]">
                {t('nav.workspacesLabel')}
              </p>
              <div className="space-y-1">
                {workspaceLinks.map((item) => (
                  <Link
                    key={item.href}
                    href={item.href}
                    onClick={() => setMobileOpen(false)}
                    className={cn(
                      'block rounded-xl px-3.5 py-2 text-sm font-medium',
                      isActive(item.href)
                        ? 'bg-[#164E47]/10 text-[#164E47]'
                        : 'text-[#4A5759] hover:bg-[#F1EFEA] hover:text-[#1C2526]',
                    )}
                  >
                    {item.label}
                  </Link>
                ))}
              </div>
            </div>

            <div className="flex flex-col gap-2.5 border-t border-[#E2DDD4] pt-4">
              <Link
                href="/auth/login"
                onClick={() => setMobileOpen(false)}
                className="inline-flex min-h-[44px] items-center justify-center rounded-xl border border-[#D6CFC2] bg-white px-4 py-2.5 text-sm font-medium text-[#1C2526]"
              >
                {t('nav.signIn')}
              </Link>
              <Link
                href="/auth/signup"
                onClick={() => setMobileOpen(false)}
                className="inline-flex min-h-[44px] items-center justify-center gap-2 rounded-full bg-[#164E47] px-5 py-2.5 text-sm font-medium text-white"
              >
                <span>{t('nav.getStarted')}</span>
                <ArrowUpRight className="h-4 w-4" strokeWidth={1.5} aria-hidden="true" />
              </Link>
            </div>
          </nav>
        </div>
      )}
    </header>
  );
}
