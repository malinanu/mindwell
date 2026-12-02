'use client';

import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { Eye, FileEdit, Plus, Send } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { apiClient } from '@/lib/api/client';
import type { components } from '@/lib/api/schema';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import { MarkdownContent } from '@/components/markdown-content';

type Article = components['schemas']['Article'];
type LocaleCode = 'en' | 'si' | 'ta';
type StatusFilter = 'all' | 'published' | 'draft';

export default function AdminCmsPage() {
  const t = useTranslations('Cms');

  const [articles, setArticles] = useState<Article[]>([]);
  const [loading, setLoading] = useState(true);
  const [filterLocale, setFilterLocale] = useState<'' | LocaleCode>('');
  const [filterStatus, setFilterStatus] = useState<StatusFilter>('all');

  const [editingId, setEditingId] = useState<string | null>(null);
  const [slug, setSlug] = useState('');
  const [locale, setLocale] = useState<LocaleCode>('en');
  const [title, setTitle] = useState('');
  const [tagsInput, setTagsInput] = useState('');
  const [bodyMd, setBodyMd] = useState('');
  const [publishOnCreate, setPublishOnCreate] = useState(false);
  const [previewMode, setPreviewMode] = useState(false);
  const [saving, setSaving] = useState(false);
  const [statusMessage, setStatusMessage] = useState('');
  const [errorMessage, setErrorMessage] = useState('');

  const loadArticles = useCallback(async () => {
    setLoading(true);
    try {
      const { data } = await apiClient.GET('/admin/articles', {
        params: {
          query: {
            locale: filterLocale || undefined,
            status: filterStatus,
          },
        },
      });
      setArticles(data?.articles ?? []);
    } catch {
      setArticles([]);
    } finally {
      setLoading(false);
    }
  }, [filterLocale, filterStatus]);

  useEffect(() => {
    void loadArticles();
  }, [loadArticles]);

  function resetForm() {
    setEditingId(null);
    setSlug('');
    setLocale('en');
    setTitle('');
    setTagsInput('');
    setBodyMd('');
    setPublishOnCreate(false);
    setPreviewMode(false);
    setErrorMessage('');
  }

  function startEdit(a: Article) {
    setEditingId(a.id);
    setSlug(a.slug);
    setLocale((a.locale as LocaleCode) || 'en');
    setTitle(a.title);
    setTagsInput(a.tags.join(', '));
    setBodyMd(a.body_md);
    setPreviewMode(false);
    setStatusMessage('');
    setErrorMessage('');
  }

  async function handleSave(e: FormEvent) {
    e.preventDefault();
    setSaving(true);
    setErrorMessage('');
    setStatusMessage('');

    const tags = tagsInput
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);

    try {
      if (editingId) {
        const { data, error } = await apiClient.PUT('/admin/articles/{id}', {
          params: { path: { id: editingId } },
          body: {
            slug: slug.trim(),
            locale,
            title: title.trim(),
            body_md: bodyMd,
            tags,
          },
        });
        if (error || !data) {
          setErrorMessage(t('saveError'));
          return;
        }
        setStatusMessage(t('updatedSuccess'));
      } else {
        const { data, error } = await apiClient.POST('/admin/articles', {
          body: {
            slug: slug.trim(),
            locale,
            title: title.trim(),
            body_md: bodyMd,
            tags,
            publish: publishOnCreate,
          },
        });
        if (error || !data) {
          setErrorMessage(t('saveError'));
          return;
        }
        setEditingId(data.id);
        setStatusMessage(t('createdSuccess'));
      }
      await loadArticles();
    } finally {
      setSaving(false);
    }
  }

  async function handleTogglePublish(a: Article) {
    setErrorMessage('');
    setStatusMessage('');
    const nextPublished = !a.published_at;
    const { data, error } = await apiClient.POST('/admin/articles/{id}/publish', {
      params: { path: { id: a.id } },
      body: { published: nextPublished },
    });
    if (error || !data) {
      setErrorMessage(t('saveError'));
      return;
    }
    setStatusMessage(nextPublished ? t('publishedSuccess') : t('unpublishedSuccess'));
    await loadArticles();
  }

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight text-[#1C2526]">{t('title')}</h1>
          <p className="text-sm text-[#4A5759]">{t('subtitle')}</p>
        </div>
        <Button type="button" onClick={resetForm}>
          <Plus className="h-4 w-4" aria-hidden="true" />
          {t('newArticle')}
        </Button>
      </header>

      <div className="grid gap-6 lg:grid-cols-12">
        <Card variant="elevated" className="space-y-4 lg:col-span-5">
          <div className="flex flex-wrap gap-2">
            <Select
              aria-label={t('filterLocaleLabel')}
              value={filterLocale}
              onChange={(e) => setFilterLocale(e.target.value as '' | LocaleCode)}
              className="flex-1"
            >
              <option value="">{t('allLocales')}</option>
              <option value="en">EN</option>
              <option value="si">SI</option>
              <option value="ta">TA</option>
            </Select>
            <Select
              aria-label={t('filterStatusLabel')}
              value={filterStatus}
              onChange={(e) => setFilterStatus(e.target.value as StatusFilter)}
              className="flex-1"
            >
              <option value="all">{t('statusAll')}</option>
              <option value="published">{t('statusPublished')}</option>
              <option value="draft">{t('statusDraft')}</option>
            </Select>
          </div>

          {loading ? (
            <p className="text-sm text-[#4A5759]">{t('loading')}</p>
          ) : articles.length === 0 ? (
            <p className="text-sm text-[#4A5759]">{t('empty')}</p>
          ) : (
            <ul className="divide-y divide-[#E2DDD4]">
              {articles.map((a) => {
                const isPub = Boolean(a.published_at);
                const isSelected = editingId === a.id;
                return (
                  <li
                    key={a.id}
                    className={`space-y-2 py-3 ${isSelected ? 'rounded-xl bg-[#F1EFEA]/70 px-2.5' : ''}`}
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex items-center gap-1.5">
                        <Badge variant="neutral">{a.locale.toUpperCase()}</Badge>
                        <Badge variant={isPub ? 'clinical' : 'nonClinical'}>
                          {isPub ? t('statusPublished') : t('statusDraft')}
                        </Badge>
                      </div>
                      <span className="font-mono text-xs text-[#4A5759]">{a.slug}</span>
                    </div>
                    <p className="text-sm font-medium text-[#1C2526]">{a.title}</p>
                    <div className="flex flex-wrap gap-2">
                      <Button size="sm" variant="outline" onClick={() => startEdit(a)}>
                        <FileEdit className="h-3.5 w-3.5" aria-hidden="true" />
                        {t('editAction')}
                      </Button>
                      <Button size="sm" variant="outline" onClick={() => handleTogglePublish(a)}>
                        <Send className="h-3.5 w-3.5" aria-hidden="true" />
                        {isPub ? t('unpublishAction') : t('publishAction')}
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </Card>

        <Card variant="elevated" className="space-y-4 lg:col-span-7">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#E2DDD4] pb-3">
            <h2 className="text-base font-semibold text-[#1C2526]">
              {editingId ? t('editHeading') : t('createHeading')}
            </h2>
            <div className="flex gap-2">
              <Button
                type="button"
                size="sm"
                variant={!previewMode ? 'default' : 'outline'}
                onClick={() => setPreviewMode(false)}
              >
                <FileEdit className="h-3.5 w-3.5" aria-hidden="true" />
                {t('writeTab')}
              </Button>
              <Button
                type="button"
                size="sm"
                variant={previewMode ? 'default' : 'outline'}
                onClick={() => setPreviewMode(true)}
              >
                <Eye className="h-3.5 w-3.5" aria-hidden="true" />
                {t('previewTab')}
              </Button>
            </div>
          </div>

          {previewMode ? (
            <div className="space-y-4 rounded-xl border border-[#E2DDD4] bg-[#F9F8F6] p-5">
              <div className="flex flex-wrap items-center gap-2">
                <Badge variant="neutral">{locale.toUpperCase()}</Badge>
                {tagsInput
                  .split(',')
                  .map((s) => s.trim())
                  .filter(Boolean)
                  .map((tag) => (
                    <Badge key={tag} variant="neutral">
                      {tag}
                    </Badge>
                  ))}
              </div>
              <h3 className="text-2xl font-semibold tracking-tight text-[#1C2526]">
                {title || t('untitledPreview')}
              </h3>
              <MarkdownContent content={bodyMd || ''} />
            </div>
          ) : (
            <form onSubmit={handleSave} className="space-y-4">
              <div className="grid gap-4 sm:grid-cols-3">
                <div className="space-y-1.5 sm:col-span-2">
                  <label htmlFor="cms-slug" className="block text-sm font-medium text-[#1C2526]">
                    {t('slugLabel')}
                  </label>
                  <Input
                    id="cms-slug"
                    required
                    placeholder="starting-therapy"
                    value={slug}
                    onChange={(e) => setSlug(e.target.value)}
                    className="font-mono"
                  />
                </div>
                <div className="space-y-1.5">
                  <label htmlFor="cms-locale" className="block text-sm font-medium text-[#1C2526]">
                    {t('localeLabel')}
                  </label>
                  <Select
                    id="cms-locale"
                    value={locale}
                    onChange={(e) => setLocale(e.target.value as LocaleCode)}
                  >
                    <option value="en">English (en)</option>
                    <option value="si">සිංහල (si)</option>
                    <option value="ta">தமிழ் (ta)</option>
                  </Select>
                </div>
              </div>

              <div className="space-y-1.5">
                <label htmlFor="cms-title" className="block text-sm font-medium text-[#1C2526]">
                  {t('titleLabel')}
                </label>
                <Input
                  id="cms-title"
                  required
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                />
              </div>

              <div className="space-y-1.5">
                <label htmlFor="cms-tags" className="block text-sm font-medium text-[#1C2526]">
                  {t('tagsLabel')}
                </label>
                <Input
                  id="cms-tags"
                  placeholder="getting-started, mental-health"
                  value={tagsInput}
                  onChange={(e) => setTagsInput(e.target.value)}
                />
              </div>

              <div className="space-y-1.5">
                <label htmlFor="cms-body" className="block text-sm font-medium text-[#1C2526]">
                  {t('bodyLabel')}
                </label>
                <Textarea
                  id="cms-body"
                  required
                  rows={10}
                  value={bodyMd}
                  onChange={(e) => setBodyMd(e.target.value)}
                  className="font-mono text-xs"
                />
              </div>

              {!editingId && (
                <label className="flex items-center gap-2 text-sm text-[#1C2526]">
                  <input
                    type="checkbox"
                    checked={publishOnCreate}
                    onChange={(e) => setPublishOnCreate(e.target.checked)}
                    className="h-4 w-4 rounded border-[#E2DDD4]"
                  />
                  {t('publishImmediately')}
                </label>
              )}

              {errorMessage && (
                <p
                  role="alert"
                  className="rounded-xl border border-[#9E2A2B]/25 bg-[#9E2A2B]/8 px-3.5 py-2.5 text-sm text-[#9E2A2B]"
                >
                  {errorMessage}
                </p>
              )}
              {statusMessage && (
                <p className="rounded-xl border border-[#164E47]/25 bg-[#164E47]/8 px-3.5 py-2.5 text-sm text-[#164E47]">
                  {statusMessage}
                </p>
              )}

              <div className="flex flex-wrap gap-2">
                <Button type="submit" disabled={saving}>
                  {saving ? t('saving') : editingId ? t('updateAction') : t('createAction')}
                </Button>
                {editingId && (
                  <Button type="button" variant="outline" onClick={resetForm}>
                    {t('cancelEdit')}
                  </Button>
                )}
              </div>
            </form>
          )}
        </Card>
      </div>
    </div>
  );
}
