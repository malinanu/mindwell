import createClient, { type Middleware } from 'openapi-fetch';
import type { paths } from './schema';

const baseUrl =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, '') ?? 'http://localhost:8080/v1';

function readCookie(name: string): string | undefined {
  if (typeof document === 'undefined') return undefined;
  const match = document.cookie
    .split('; ')
    .find((row) => row.startsWith(`${name}=`));
  return match ? decodeURIComponent(match.split('=').slice(1).join('=')) : undefined;
}

const csrfMiddleware: Middleware = {
  async onRequest({ request }) {
    const method = request.method.toUpperCase();
    if (method === 'POST' || method === 'PUT' || method === 'PATCH' || method === 'DELETE') {
      const csrf = readCookie('mw_csrf');
      if (csrf) {
        request.headers.set('X-CSRF-Token', csrf);
      }
    }
    return request;
  },
};

export const apiClient = createClient<paths>({
  baseUrl,
  credentials: 'include',
});

apiClient.use(csrfMiddleware);
