import createMiddleware from 'next-intl/middleware';
import { NextResponse, type NextRequest } from 'next/server';
import { routing } from './i18n/routing';

const intlMiddleware = createMiddleware(routing);

const protectedPrefixes = ['/dashboard', '/portal', '/console'];

export default function middleware(request: NextRequest) {
  const response = intlMiddleware(request);

  // Auth middleware hook: protect authenticated route groups when session cookie is absent
  // in production/enforcement mode (skipping in local foundation preview unless cookie check enabled).
  const pathname = request.nextUrl.pathname;
  const pathWithoutLocale = pathname.replace(/^\/(en|si|ta)(?=\/|$)/, '') || '/';
  const isProtected = protectedPrefixes.some((p) => pathWithoutLocale.startsWith(p));

  if (isProtected && process.env.NEXT_PUBLIC_ENFORCE_AUTH_MIDDLEWARE === 'true') {
    const hasSession = request.cookies.has('mw_session');
    if (!hasSession) {
      const localeMatch = pathname.match(/^\/(en|si|ta)/);
      const locale = localeMatch ? localeMatch[1] : routing.defaultLocale;
      return NextResponse.redirect(new URL(`/${locale}`, request.url));
    }
  }

  return response;
}

export const config = {
  matcher: ['/', '/(en|si|ta)/:path*'],
};
