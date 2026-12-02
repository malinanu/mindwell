'use client';

import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { useTranslations } from 'next-intl';
import { Link } from '@/i18n/routing';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';

type AdminTab = 'users' | 'config' | 'operations' | 'audit';
type UserSummary = components['schemas']['AdminUserSummary'];
type SessionInfo = components['schemas']['SessionInfo'];
type PlatformConfig = components['schemas']['PlatformConfig'];
type AuditEntry = components['schemas']['AuditLogEntry'];
type ConsentKind = components['schemas']['PublishConsentDocumentRequest']['kind'];
type LocaleCode = 'en' | 'si' | 'ta';

interface HelpLineInput {
  number: string;
  label: string;
  description: string;
}

const DEFAULT_HELP_NOTICE =
  'MindWell is not an emergency service. If you are in immediate danger, contact a 24/7 helpline below.';

const DEFAULT_HELP_LINES: HelpLineInput[] = [
  { number: '1333', label: 'CCCline', description: '24/7 free & confidential' },
  { number: '1926', label: 'National Mental Health Helpline', description: 'Phone & SMS' },
  { number: '011 269 2909', label: 'Sri Lanka Sumithrayo', description: 'Emotional support' },
  { number: '1990', label: 'Suwa Seriya', description: 'Emergency ambulance' },
  { number: '119', label: 'Emergency Police', description: 'Police emergency' },
];

export default function AdminConsolePage() {
  const tShell = useTranslations('Shells');
  const t = useTranslations('Admin');
  const tHub = useTranslations('Hub');

  const [tab, setTab] = useState<AdminTab>('users');

  // Users & Sessions
  const [searchQuery, setSearchQuery] = useState('');
  const [users, setUsers] = useState<UserSummary[]>([]);
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null);
  const [sessions, setSessions] = useState<SessionInfo[]>([]);

  // Config
  const [configs, setConfigs] = useState<PlatformConfig[]>([]);
  const [configKey, setConfigKey] = useState('help_numbers');
  const [configJson, setConfigJson] = useState('{}');
  const [configReason, setConfigReason] = useState('');
  const [configError, setConfigError] = useState('');
  const [configSaved, setConfigSaved] = useState('');

  // Structured config helpers
  const [helpLocale, setHelpLocale] = useState<LocaleCode>('en');
  const [helpNotice, setHelpNotice] = useState(DEFAULT_HELP_NOTICE);
  const [helpLines, setHelpLines] = useState<HelpLineInput[]>(DEFAULT_HELP_LINES);
  const [kwEn, setKwEn] = useState('');
  const [kwSi, setKwSi] = useState('');
  const [kwTa, setKwTa] = useState('');
  const [retAuditDays, setRetAuditDays] = useState('2555');
  const [retNotesDays, setRetNotesDays] = useState('2555');
  const [retGraceDays, setRetGraceDays] = useState('30');

  // Operations: Assignment reassignment & Consent publishing
  const [assignId, setAssignId] = useState('');
  const [newPracId, setNewPracId] = useState('');
  const [reassignReason, setReassignReason] = useState('');
  const [reassignStatus, setReassignStatus] = useState('');

  const [consentKind, setConsentKind] = useState<ConsentKind>('terms');
  const [consentLocale, setConsentLocale] = useState<LocaleCode>('en');
  const [consentTitle, setConsentTitle] = useState('');
  const [consentBody, setConsentBody] = useState('');
  const [consentStatus, setConsentStatus] = useState('');

  // Audit
  const [entityFilter, setEntityFilter] = useState('');
  const [actionFilter, setActionFilter] = useState('');
  const [auditEntries, setAuditEntries] = useState<AuditEntry[]>([]);

  const hydrateStructuredFromConfigs = useCallback(
    (list: PlatformConfig[], key: string, targetLocale: LocaleCode = helpLocale) => {
      const found = list.find((c) => c.key === key);
      if (!found) {
        if (key === 'help_numbers') {
          setHelpNotice(DEFAULT_HELP_NOTICE);
          setHelpLines(DEFAULT_HELP_LINES);
        }
        return;
      }
      setConfigJson(JSON.stringify(found.value, null, 2));
      if (key === 'help_numbers') {
        const v = found.value as Record<string, unknown>;
        const hasLocaleMap = 'en' in v || 'si' in v || 'ta' in v;
        const locObj = hasLocaleMap
          ? (v[targetLocale] as Record<string, unknown> | undefined)
          : v;
        if (!locObj) {
          setHelpNotice(DEFAULT_HELP_NOTICE);
          setHelpLines(DEFAULT_HELP_LINES);
          return;
        }
        setHelpNotice(
          typeof locObj.not_emergency_notice === 'string' && locObj.not_emergency_notice.trim()
            ? locObj.not_emergency_notice
            : DEFAULT_HELP_NOTICE,
        );
        if (Array.isArray(locObj.lines)) {
          const parsed = locObj.lines
            .filter((x): x is Record<string, unknown> => Boolean(x && typeof x === 'object'))
            .map((x) => ({
              number: String(x.number ?? ''),
              label: String(x.label ?? ''),
              description: String(x.description ?? ''),
            }));
          setHelpLines(parsed.length > 0 ? parsed : DEFAULT_HELP_LINES);
        } else {
          setHelpLines(DEFAULT_HELP_LINES);
        }
      } else if (key === 'crisis_keywords') {
        const v = found.value as Record<string, unknown>;
        setKwEn(Array.isArray(v.en) ? v.en.join(', ') : '');
        setKwSi(Array.isArray(v.si) ? v.si.join(', ') : '');
        setKwTa(Array.isArray(v.ta) ? v.ta.join(', ') : '');
      } else if (key === 'retention_periods') {
        const v = found.value as Record<string, unknown>;
        if (v.audit_log_days !== undefined) setRetAuditDays(String(v.audit_log_days));
        if (v.session_notes_days !== undefined) setRetNotesDays(String(v.session_notes_days));
        if (v.deleted_account_grace_days !== undefined) setRetGraceDays(String(v.deleted_account_grace_days));
      }
    },
    [helpLocale],
  );

  const loadConfigs = useCallback(async () => {
    try {
      const { data } = await apiClient.GET('/admin/config');
      if (data?.configs) {
        setConfigs(data.configs);
        hydrateStructuredFromConfigs(data.configs, configKey, helpLocale);
      }
    } catch {
      // ignore on unauthenticated initial render
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (tab === 'config') {
      void loadConfigs();
    }
  }, [tab, loadConfigs]);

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

  async function handleViewSessions(id: string) {
    setSelectedUserId(id);
    const { data } = await apiClient.GET('/admin/users/{id}/sessions', {
      params: { path: { id } },
    });
    setSessions(data?.sessions ?? []);
  }

  async function saveConfigPayload(key: string, value: Record<string, unknown>) {
    setConfigError('');
    setConfigSaved('');
    const { data, error } = await apiClient.PUT('/admin/config/{key}', {
      params: { path: { key } },
      body: { value, reason: configReason || 'console_update' },
    });
    if (error || !data) {
      setConfigError(t('configSaveError'));
      return;
    }
    setConfigJson(JSON.stringify(data.value, null, 2));
    setConfigSaved(t('configSavedMessage', { key: data.key, version: data.version }));
    await loadConfigs();
  }

  async function handleSaveStructuredConfig(e: FormEvent) {
    e.preventDefault();
    if (configKey === 'help_numbers') {
      const existing = configs.find((c) => c.key === 'help_numbers')?.value ?? {};
      const nextVal: Record<string, unknown> = {
        ...existing,
        [helpLocale]: {
          not_emergency_notice: helpNotice.trim(),
          lines: helpLines.filter((l) => l.number.trim() && l.label.trim()),
        },
      };
      await saveConfigPayload('help_numbers', nextVal);
      return;
    }
    if (configKey === 'crisis_keywords') {
      const splitKw = (s: string) =>
        s
          .split(',')
          .map((x) => x.trim())
          .filter(Boolean);
      await saveConfigPayload('crisis_keywords', {
        en: splitKw(kwEn),
        si: splitKw(kwSi),
        ta: splitKw(kwTa),
      });
      return;
    }
    if (configKey === 'retention_periods') {
      await saveConfigPayload('retention_periods', {
        audit_log_days: Number(retAuditDays) || 2555,
        session_notes_days: Number(retNotesDays) || 2555,
        deleted_account_grace_days: Number(retGraceDays) || 30,
      });
      return;
    }
    await handleSaveRawConfig(e);
  }

  async function handleSaveRawConfig(e: FormEvent) {
    e.preventDefault();
    setConfigError('');
    let parsed: Record<string, unknown> = {};
    try {
      parsed = JSON.parse(configJson) as Record<string, unknown>;
    } catch (err) {
      setConfigError(err instanceof Error ? err.message : 'Invalid JSON');
      return;
    }
    await saveConfigPayload(configKey, parsed);
  }

  async function handleReassign(e: FormEvent) {
    e.preventDefault();
    setReassignStatus('');
    const { data, error } = await apiClient.POST('/admin/assignments/{id}/reassign', {
      params: { path: { id: assignId.trim() } },
      body: {
        new_practitioner_id: newPracId.trim(),
        reason: reassignReason.trim(),
      },
    });
    if (error || !data) {
      setReassignStatus(t('reassignError'));
      return;
    }
    setReassignStatus(t('reassignSuccess', { id: data.id }));
  }

  async function handlePublishConsent(e: FormEvent) {
    e.preventDefault();
    setConsentStatus('');
    const { data, error } = await apiClient.POST('/admin/consents/documents', {
      body: {
        kind: consentKind,
        locale: consentLocale,
        title: consentTitle.trim(),
        body_md: consentBody,
      },
    });
    if (error || !data) {
      setConsentStatus(t('consentPublishError'));
      return;
    }
    setConsentStatus(t('consentPublishSuccess', { version: data.version }));
    setConsentTitle('');
    setConsentBody('');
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
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
          {tShell('adminTitle')}
        </h1>
        <p className="text-sm text-[#4A5759]">{tShell('adminSubtitle')}</p>
      </header>

      <nav className="flex flex-wrap gap-2" aria-label={tShell('adminTitle')}>
        <Button variant={tab === 'users' ? 'default' : 'outline'} onClick={() => setTab('users')}>
          {t('navUsers')}
        </Button>
        <Button variant={tab === 'config' ? 'default' : 'outline'} onClick={() => setTab('config')}>
          {t('navConfig')}
        </Button>
        <Button
          variant={tab === 'operations' ? 'default' : 'outline'}
          onClick={() => setTab('operations')}
        >
          {t('navOperations')}
        </Button>
        <Button variant={tab === 'audit' ? 'default' : 'outline'} onClick={() => setTab('audit')}>
          {t('navAudit')}
        </Button>
      </nav>

      <nav
        className="flex flex-wrap items-center gap-2 border-t border-[#E2DDD4] pt-4"
        aria-label={tHub('adminLinksLabel')}
      >
        <span className="text-xs font-medium uppercase tracking-wider text-[#4A5759]">
          {tHub('adminLinksLabel')}:
        </span>
        <Link
          href="/console/crisis"
          className="rounded-full border border-[#E2DDD4] bg-white px-3.5 py-1.5 text-xs font-medium text-[#1C2526] transition-colors hover:border-[#164E47]"
        >
          {tHub('admin.crisis')}
        </Link>
        <Link
          href="/console/practitioners"
          className="rounded-full border border-[#E2DDD4] bg-white px-3.5 py-1.5 text-xs font-medium text-[#1C2526] transition-colors hover:border-[#164E47]"
        >
          {tHub('admin.practitioners')}
        </Link>
        <Link
          href="/console/orgs"
          className="rounded-full border border-[#E2DDD4] bg-white px-3.5 py-1.5 text-xs font-medium text-[#1C2526] transition-colors hover:border-[#164E47]"
        >
          {tHub('admin.orgs')}
        </Link>
        <Link
          href="/console/cms"
          className="rounded-full border border-[#E2DDD4] bg-white px-3.5 py-1.5 text-xs font-medium text-[#1C2526] transition-colors hover:border-[#164E47]"
        >
          {tHub('admin.cms')}
        </Link>
      </nav>

      {tab === 'users' && (
        <div className="space-y-4">
          <Card variant="elevated" className="space-y-4">
            <form onSubmit={handleSearchUsers} className="flex flex-wrap gap-3">
              <Input
                type="text"
                aria-label={t('searchPlaceholder')}
                placeholder={t('searchPlaceholder')}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="flex-1"
              />
              <Button type="submit">{t('searchAction')}</Button>
            </form>

            {users.length === 0 ? (
              <p className="text-sm text-[#4A5759]">{t('emptyUsers')}</p>
            ) : (
              <ul className="divide-y divide-[#E2DDD4]">
                {users.map((u) => (
                  <li key={u.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-xs text-[#1C2526]">{u.id}</span>
                      <Badge variant="neutral">
                        {u.status} · {u.roles.join(', ')}
                      </Badge>
                    </div>
                    <div className="flex flex-wrap gap-2">
                      <Button size="sm" variant="outline" onClick={() => handleViewSessions(u.id)}>
                        {t('viewSessionsAction')}
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => handleSuspend(u.id, u.status !== 'suspended')}
                      >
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

          {selectedUserId && (
            <Card variant="elevated" className="space-y-3">
              <h2 className="text-base font-semibold text-[#1C2526]">
                {t('sessionsHeading', { userId: selectedUserId })}
              </h2>
              {sessions.length === 0 ? (
                <p className="text-sm text-[#4A5759]">{t('sessionsEmpty')}</p>
              ) : (
                <ul className="divide-y divide-[#E2DDD4] text-xs">
                  {sessions.map((s) => (
                    <li key={s.id} className="flex flex-wrap items-center justify-between gap-2 py-2.5">
                      <div className="space-y-0.5">
                        <p className="font-mono text-[#1C2526]">{s.id}</p>
                        <p className="text-[#4A5759]">
                          {s.active_role} · {s.device}
                        </p>
                      </div>
                      <span className="text-[#4A5759]">{s.expires_at}</span>
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          )}
        </div>
      )}

      {tab === 'config' && (
        <div className="space-y-6">
          <Card variant="elevated" className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap gap-2">
                {(['help_numbers', 'crisis_keywords', 'retention_periods'] as const).map((k) => (
                  <Button
                    key={k}
                    type="button"
                    size="sm"
                    variant={configKey === k ? 'default' : 'outline'}
                    onClick={() => {
                      setConfigKey(k);
                      hydrateStructuredFromConfigs(configs, k);
                    }}
                  >
                    {k}
                  </Button>
                ))}
              </div>
              <Button type="button" size="sm" variant="outline" onClick={loadConfigs}>
                {t('configRefresh')}
              </Button>
            </div>

            <form onSubmit={handleSaveStructuredConfig} className="space-y-4">
              {configKey === 'help_numbers' && (
                <div className="space-y-3 rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] p-4">
                  <div className="grid gap-3 sm:grid-cols-3">
                    <div className="space-y-1">
                      <label htmlFor="help-loc" className="block text-xs font-medium text-[#1C2526]">
                        {t('configLocaleLabel')}
                      </label>
                      <Select
                        id="help-loc"
                        value={helpLocale}
                        onChange={(e) => {
                          const nextLoc = e.target.value as LocaleCode;
                          setHelpLocale(nextLoc);
                          hydrateStructuredFromConfigs(configs, 'help_numbers', nextLoc);
                        }}
                      >
                        <option value="en">EN</option>
                        <option value="si">SI</option>
                        <option value="ta">TA</option>
                      </Select>
                    </div>
                    <div className="space-y-1 sm:col-span-2">
                      <label htmlFor="help-notice" className="block text-xs font-medium text-[#1C2526]">
                        {t('helpNoticeLabel')}
                      </label>
                      <Input
                        id="help-notice"
                        value={helpNotice}
                        onChange={(e) => setHelpNotice(e.target.value)}
                      />
                    </div>
                  </div>
                  <div className="space-y-2">
                    {helpLines.map((line, idx) => (
                      <div key={idx} className="grid gap-2 sm:grid-cols-3">
                        <Input
                          aria-label="Number"
                          placeholder="1333"
                          value={line.number}
                          onChange={(e) => {
                            const next = [...helpLines];
                            next[idx] = { ...line, number: e.target.value };
                            setHelpLines(next);
                          }}
                        />
                        <Input
                          aria-label="Label"
                          placeholder="CCCline"
                          value={line.label}
                          onChange={(e) => {
                            const next = [...helpLines];
                            next[idx] = { ...line, label: e.target.value };
                            setHelpLines(next);
                          }}
                        />
                        <Input
                          aria-label="Description"
                          placeholder="24/7 free"
                          value={line.description}
                          onChange={(e) => {
                            const next = [...helpLines];
                            next[idx] = { ...line, description: e.target.value };
                            setHelpLines(next);
                          }}
                        />
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {configKey === 'crisis_keywords' && (
                <div className="space-y-3 rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] p-4">
                  <div className="space-y-1">
                    <label htmlFor="kw-en" className="block text-xs font-medium text-[#1C2526]">
                      EN ({t('keywordsHint')})
                    </label>
                    <Input id="kw-en" value={kwEn} onChange={(e) => setKwEn(e.target.value)} />
                  </div>
                  <div className="space-y-1">
                    <label htmlFor="kw-si" className="block text-xs font-medium text-[#1C2526]">
                      SI ({t('keywordsHint')})
                    </label>
                    <Input id="kw-si" value={kwSi} onChange={(e) => setKwSi(e.target.value)} />
                  </div>
                  <div className="space-y-1">
                    <label htmlFor="kw-ta" className="block text-xs font-medium text-[#1C2526]">
                      TA ({t('keywordsHint')})
                    </label>
                    <Input id="kw-ta" value={kwTa} onChange={(e) => setKwTa(e.target.value)} />
                  </div>
                </div>
              )}

              {configKey === 'retention_periods' && (
                <div className="grid gap-3 rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] p-4 sm:grid-cols-3">
                  <div className="space-y-1">
                    <label htmlFor="ret-audit" className="block text-xs font-medium text-[#1C2526]">
                      {t('retAuditDaysLabel')}
                    </label>
                    <Input
                      id="ret-audit"
                      type="number"
                      value={retAuditDays}
                      onChange={(e) => setRetAuditDays(e.target.value)}
                    />
                  </div>
                  <div className="space-y-1">
                    <label htmlFor="ret-notes" className="block text-xs font-medium text-[#1C2526]">
                      {t('retNotesDaysLabel')}
                    </label>
                    <Input
                      id="ret-notes"
                      type="number"
                      value={retNotesDays}
                      onChange={(e) => setRetNotesDays(e.target.value)}
                    />
                  </div>
                  <div className="space-y-1">
                    <label htmlFor="ret-grace" className="block text-xs font-medium text-[#1C2526]">
                      {t('retGraceDaysLabel')}
                    </label>
                    <Input
                      id="ret-grace"
                      type="number"
                      value={retGraceDays}
                      onChange={(e) => setRetGraceDays(e.target.value)}
                    />
                  </div>
                </div>
              )}

              <div className="space-y-1.5">
                <label htmlFor="cfg-key" className="block text-sm font-medium text-[#1C2526]">
                  {t('configKeyLabel')}
                </label>
                <Input
                  id="cfg-key"
                  type="text"
                  value={configKey}
                  onChange={(e) => setConfigKey(e.target.value)}
                />
              </div>
              <div className="space-y-1.5">
                <label htmlFor="cfg-val" className="block text-sm font-medium text-[#1C2526]">
                  {t('configValueLabel')}
                </label>
                <Textarea
                  id="cfg-val"
                  rows={4}
                  value={configJson}
                  onChange={(e) => setConfigJson(e.target.value)}
                  className="font-mono text-xs"
                />
              </div>
              <div className="space-y-1.5">
                <label htmlFor="cfg-reason" className="block text-sm font-medium text-[#1C2526]">
                  {t('configReasonLabel')}
                </label>
                <Input
                  id="cfg-reason"
                  type="text"
                  value={configReason}
                  onChange={(e) => setConfigReason(e.target.value)}
                />
              </div>
              {configError && (
                <p
                  role="alert"
                  className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]"
                >
                  {configError}
                </p>
              )}
              {configSaved && (
                <p className="rounded-xl border border-[#164E47]/25 bg-[#164E47]/8 px-3.5 py-2.5 text-sm text-[#164E47]">
                  {configSaved}
                </p>
              )}
              <div className="flex flex-wrap gap-2">
                <Button type="submit">{t('configSave')}</Button>
                <Button type="button" variant="outline" onClick={handleSaveRawConfig}>
                  {t('configSaveRaw')}
                </Button>
              </div>
            </form>
          </Card>
        </div>
      )}

      {tab === 'operations' && (
        <div className="grid gap-6 lg:grid-cols-2">
          <Card variant="elevated" className="space-y-4">
            <h2 className="text-base font-semibold text-[#1C2526]">{t('reassignHeading')}</h2>
            <form onSubmit={handleReassign} className="space-y-3">
              <div className="space-y-1">
                <label htmlFor="reassign-id" className="block text-xs font-medium text-[#1C2526]">
                  {t('assignmentIdLabel')}
                </label>
                <Input
                  id="reassign-id"
                  required
                  value={assignId}
                  onChange={(e) => setAssignId(e.target.value)}
                  className="font-mono"
                />
              </div>
              <div className="space-y-1">
                <label htmlFor="reassign-prac" className="block text-xs font-medium text-[#1C2526]">
                  {t('newPractitionerIdLabel')}
                </label>
                <Input
                  id="reassign-prac"
                  required
                  value={newPracId}
                  onChange={(e) => setNewPracId(e.target.value)}
                  className="font-mono"
                />
              </div>
              <div className="space-y-1">
                <label htmlFor="reassign-reason" className="block text-xs font-medium text-[#1C2526]">
                  {t('reassignReasonLabel')}
                </label>
                <Input
                  id="reassign-reason"
                  required
                  value={reassignReason}
                  onChange={(e) => setReassignReason(e.target.value)}
                />
              </div>
              {reassignStatus && <p className="text-sm text-[#164E47]">{reassignStatus}</p>}
              <Button type="submit">{t('reassignAction')}</Button>
            </form>
          </Card>

          <Card variant="elevated" className="space-y-4">
            <h2 className="text-base font-semibold text-[#1C2526]">{t('consentPublishHeading')}</h2>
            <form onSubmit={handlePublishConsent} className="space-y-3">
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-1">
                  <label htmlFor="consent-kind" className="block text-xs font-medium text-[#1C2526]">
                    {t('consentKindLabel')}
                  </label>
                  <Select
                    id="consent-kind"
                    value={consentKind}
                    onChange={(e) => setConsentKind(e.target.value as ConsentKind)}
                  >
                    <option value="terms">terms</option>
                    <option value="privacy">privacy</option>
                    <option value="telehealth">telehealth</option>
                    <option value="recording">recording</option>
                    <option value="data_sharing">data_sharing</option>
                    <option value="emergency_notice">emergency_notice</option>
                    <option value="practitioner_agreement">practitioner_agreement</option>
                  </Select>
                </div>
                <div className="space-y-1">
                  <label htmlFor="consent-loc" className="block text-xs font-medium text-[#1C2526]">
                    {t('configLocaleLabel')}
                  </label>
                  <Select
                    id="consent-loc"
                    value={consentLocale}
                    onChange={(e) => setConsentLocale(e.target.value as LocaleCode)}
                  >
                    <option value="en">EN</option>
                    <option value="si">SI</option>
                    <option value="ta">TA</option>
                  </Select>
                </div>
              </div>
              <div className="space-y-1">
                <label htmlFor="consent-title" className="block text-xs font-medium text-[#1C2526]">
                  {t('consentTitleLabel')}
                </label>
                <Input
                  id="consent-title"
                  required
                  value={consentTitle}
                  onChange={(e) => setConsentTitle(e.target.value)}
                />
              </div>
              <div className="space-y-1">
                <label htmlFor="consent-body" className="block text-xs font-medium text-[#1C2526]">
                  {t('consentBodyLabel')}
                </label>
                <Textarea
                  id="consent-body"
                  required
                  rows={5}
                  value={consentBody}
                  onChange={(e) => setConsentBody(e.target.value)}
                  className="font-mono text-xs"
                />
              </div>
              {consentStatus && <p className="text-sm text-[#164E47]">{consentStatus}</p>}
              <Button type="submit">{t('consentPublishAction')}</Button>
            </form>
          </Card>
        </div>
      )}

      {tab === 'audit' && (
        <Card variant="elevated" className="space-y-4">
          <div className="flex flex-wrap gap-3">
            <Input
              type="text"
              aria-label={t('auditFilterEntity')}
              placeholder={t('auditFilterEntity')}
              value={entityFilter}
              onChange={(e) => setEntityFilter(e.target.value)}
              className="sm:w-52"
            />
            <Input
              type="text"
              aria-label={t('auditFilterAction')}
              placeholder={t('auditFilterAction')}
              value={actionFilter}
              onChange={(e) => setActionFilter(e.target.value)}
              className="sm:w-52"
            />
            <Button type="button" onClick={handleLoadAudit}>
              {t('auditRefresh')}
            </Button>
            <a
              href={`${baseApi}/admin/audit-log?format=csv`}
              className="inline-flex min-h-[44px] items-center rounded-xl border border-[#164E47] px-4 py-2 text-sm font-medium text-[#164E47] transition-colors hover:bg-[#164E47]/5"
            >
              {t('auditExportCsv')}
            </a>
          </div>

          {auditEntries.length === 0 ? (
            <p className="text-sm text-[#4A5759]">{t('emptyAudit')}</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs tabular-nums">
                <thead>
                  <tr className="border-b border-[#E2DDD4] text-[#4A5759]">
                    <th className="py-2.5 pr-3 font-medium">ID</th>
                    <th className="py-2.5 pr-3 font-medium">Role</th>
                    <th className="py-2.5 pr-3 font-medium">Action</th>
                    <th className="py-2.5 pr-3 font-medium">Entity</th>
                    <th className="py-2.5 font-medium">At</th>
                  </tr>
                </thead>
                <tbody>
                  {auditEntries.map((e) => (
                    <tr key={e.id} className="border-b border-[#F1EFEA]">
                      <td className="py-2.5 pr-3 font-mono">{e.id}</td>
                      <td className="py-2.5 pr-3">{e.actor_role}</td>
                      <td className="py-2.5 pr-3 font-medium">{e.action}</td>
                      <td className="py-2.5 pr-3">{e.entity}</td>
                      <td className="py-2.5">{e.at}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
      )}
    </div>
  );
}
