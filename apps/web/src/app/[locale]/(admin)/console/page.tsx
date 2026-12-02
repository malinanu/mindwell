'use client';

import { useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';

type AdminTab = 'users' | 'config' | 'audit';
type UserSummary = components['schemas']['AdminUserSummary'];
type AuditEntry = components['schemas']['AuditLogEntry'];

export default function AdminConsolePage() {
  const tShell = useTranslations('Shells');
  const t = useTranslations('Admin');
  const tHub = useTranslations('Hub');

  const [tab, setTab] = useState<AdminTab>('users');
  const [searchQuery, setSearchQuery] = useState('');
  const [users, setUsers] = useState<UserSummary[]>([]);
  const [configKey, setConfigKey] = useState('help_numbers');
  const [configJson, setConfigJson] = useState('{}');
  const [configReason, setConfigReason] = useState('');
  const [entityFilter, setEntityFilter] = useState('');
  const [actionFilter, setActionFilter] = useState('');
  const [auditEntries, setAuditEntries] = useState<AuditEntry[]>([]);

  async function handleSearchUsers(e: FormEvent) {
    e.preventDefault();
    const { data } = await apiClient.GET('/admin/users', {
      params: { query: { query: searchQuery } },
    });
    if (data) {
      setUsers(data.users);
    }
  }

  async function handleSuspend(id: string, suspended: boolean) {
    await apiClient.POST('/admin/users/{id}/suspend', {
      params: { path: { id } },
      body: { suspended, reason: 'admin_console_action' },
    });
  }

  async function handleResetMfa(id: string) {
    await apiClient.POST('/admin/users/{id}/reset-mfa', {
      params: { path: { id } },
    });
  }

  async function handleSaveConfig(e: FormEvent) {
    e.preventDefault();
    let parsed: Record<string, unknown> = {};
    try {
      parsed = JSON.parse(configJson) as Record<string, unknown>;
    } catch {
      return;
    }
    await apiClient.PUT('/admin/config/{key}', {
      params: { path: { key: configKey } },
      body: { value: parsed, reason: configReason || 'console_update' },
    });
  }

  async function handleLoadAudit() {
    const { data } = await apiClient.GET('/admin/audit-log', {
      params: {
        query: {
          entity: entityFilter || undefined,
          action: actionFilter || undefined,
          limit: 50,
        },
      },
    });
    if (data) {
      setAuditEntries(data.entries);
    }
  }

  const baseApi = process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, '') ?? 'http://localhost:8080/v1';

  return (
    <main className="mx-auto max-w-5xl space-y-6 px-4 py-10">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold text-[#1c2526]">{tShell('adminTitle')}</h1>
        <p className="text-sm text-[#4a5759]">{tShell('adminSubtitle')}</p>
      </header>

      <nav className="flex flex-wrap gap-2" aria-label="Admin sections">
        <Button variant={tab === 'users' ? 'default' : 'outline'} onClick={() => setTab('users')}>
          {t('navUsers')}
        </Button>
        <Button variant={tab === 'config' ? 'default' : 'outline'} onClick={() => setTab('config')}>
          {t('navConfig')}
        </Button>
        <Button variant={tab === 'audit' ? 'default' : 'outline'} onClick={() => setTab('audit')}>
          {t('navAudit')}
        </Button>
      </nav>

      <nav
        className="flex flex-wrap items-center gap-2 border-t border-[#e2ddd4] pt-3"
        aria-label={tHub('adminLinksLabel')}
      >
        <span className="text-xs font-medium uppercase tracking-wide text-[#4a5759]">
          {tHub('adminLinksLabel')}:
        </span>
        <Link
          href="/console/crisis"
          className="rounded-md border border-[#e2ddd4] bg-white px-3 py-1.5 text-sm font-medium text-[#1c2526] transition-colors hover:border-[#1d5b54]"
        >
          {tHub('admin.crisis')}
        </Link>
        <Link
          href="/console/practitioners"
          className="rounded-md border border-[#e2ddd4] bg-white px-3 py-1.5 text-sm font-medium text-[#1c2526] transition-colors hover:border-[#1d5b54]"
        >
          {tHub('admin.practitioners')}
        </Link>
        <Link
          href="/console/orgs"
          className="rounded-md border border-[#e2ddd4] bg-white px-3 py-1.5 text-sm font-medium text-[#1c2526] transition-colors hover:border-[#1d5b54]"
        >
          {tHub('admin.orgs')}
        </Link>
      </nav>

      {tab === 'users' && (
        <Card className="border-[#e2ddd4] bg-white p-6 space-y-4">
          <form onSubmit={handleSearchUsers} className="flex flex-wrap gap-3">
            <input
              type="text"
              aria-label={t('searchPlaceholder')}
              placeholder={t('searchPlaceholder')}
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="flex-1 rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
            <Button type="submit">{t('searchAction')}</Button>
          </form>

          {users.length === 0 ? (
            <p className="text-sm text-[#4a5759]">{t('emptyUsers')}</p>
          ) : (
            <ul className="divide-y divide-[#e2ddd4]">
              {users.map((u) => (
                <li key={u.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
                  <div>
                    <span className="font-mono text-xs text-[#1c2526]">{u.id}</span>
                    <span className="ml-3 rounded bg-[#faf8f5] px-2 py-0.5 text-xs text-[#4a5759]">
                      {u.status} · {u.roles.join(', ')}
                    </span>
                  </div>
                  <div className="flex gap-2">
                    <Button size="sm" variant="outline" onClick={() => handleSuspend(u.id, u.status !== 'suspended')}>
                      {u.status === 'suspended' ? t('reactivateAction') : t('suspendAction')}
                    </Button>
                    <Button size="sm" variant="outline" onClick={() => handleResetMfa(u.id)}>
                      {t('resetMfaAction')}
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      )}

      {tab === 'config' && (
        <Card className="border-[#e2ddd4] bg-white p-6">
          <form onSubmit={handleSaveConfig} className="space-y-4">
            <div>
              <label htmlFor="cfg-key" className="block text-sm font-medium text-[#1c2526]">
                {t('configKeyLabel')}
              </label>
              <input
                id="cfg-key"
                type="text"
                value={configKey}
                onChange={(e) => setConfigKey(e.target.value)}
                className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
              />
            </div>
            <div>
              <label htmlFor="cfg-val" className="block text-sm font-medium text-[#1c2526]">
                {t('configValueLabel')}
              </label>
              <textarea
                id="cfg-val"
                rows={4}
                value={configJson}
                onChange={(e) => setConfigJson(e.target.value)}
                className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 font-mono text-xs text-[#1c2526]"
              />
            </div>
            <div>
              <label htmlFor="cfg-reason" className="block text-sm font-medium text-[#1c2526]">
                {t('configReasonLabel')}
              </label>
              <input
                id="cfg-reason"
                type="text"
                value={configReason}
                onChange={(e) => setConfigReason(e.target.value)}
                className="mt-1 w-full rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
              />
            </div>
            <Button type="submit">{t('configSave')}</Button>
          </form>
        </Card>
      )}

      {tab === 'audit' && (
        <Card className="border-[#e2ddd4] bg-white p-6 space-y-4">
          <div className="flex flex-wrap gap-3">
            <input
              type="text"
              aria-label={t('auditFilterEntity')}
              placeholder={t('auditFilterEntity')}
              value={entityFilter}
              onChange={(e) => setEntityFilter(e.target.value)}
              className="rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
            <input
              type="text"
              aria-label={t('auditFilterAction')}
              placeholder={t('auditFilterAction')}
              value={actionFilter}
              onChange={(e) => setActionFilter(e.target.value)}
              className="rounded-lg border border-[#d6cfc2] bg-[#faf8f5] px-3 py-2 text-sm text-[#1c2526]"
            />
            <Button type="button" onClick={handleLoadAudit}>
              {t('auditRefresh')}
            </Button>
            <a
              href={`${baseApi}/admin/audit-log?format=csv`}
              className="inline-flex items-center rounded-lg border border-[#1d5b54] px-3 py-2 text-sm font-medium text-[#1d5b54]"
            >
              {t('auditExportCsv')}
            </a>
          </div>

          {auditEntries.length === 0 ? (
            <p className="text-sm text-[#4a5759]">{t('emptyAudit')}</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-[#e2ddd4] text-[#4a5759]">
                    <th className="py-2 pr-3">ID</th>
                    <th className="py-2 pr-3">Role</th>
                    <th className="py-2 pr-3">Action</th>
                    <th className="py-2 pr-3">Entity</th>
                    <th className="py-2">At</th>
                  </tr>
                </thead>
                <tbody>
                  {auditEntries.map((e) => (
                    <tr key={e.id} className="border-b border-[#f0ece3]">
                      <td className="py-2 pr-3 font-mono">{e.id}</td>
                      <td className="py-2 pr-3">{e.actor_role}</td>
                      <td className="py-2 pr-3 font-medium">{e.action}</td>
                      <td className="py-2 pr-3">{e.entity}</td>
                      <td className="py-2">{e.at}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
      )}
    </main>
  );
}
