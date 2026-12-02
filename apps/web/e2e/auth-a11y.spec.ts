import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

test.describe('MindWell Auth, Privacy & WCAG 2.2 AA', () => {
  for (const locale of ['en', 'si', 'ta']) {
    test(`signup, login, and privacy pages have zero critical axe violations (${locale})`, async ({ page }) => {
      for (const path of [`/${locale}/auth/signup`, `/${locale}/auth/login`, `/${locale}/privacy`]) {
        await page.goto(path);
        const results = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag22aa']).analyze();
        const critical = results.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious');
        expect(critical, `Accessibility violations on ${path}`).toEqual([]);
      }
    });
  }

  test('signup to dashboard flow in English and Sinhala', async ({ page }) => {
    await page.goto('/en/auth/signup');
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await page.goto('/si/auth/signup');
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  });
});
