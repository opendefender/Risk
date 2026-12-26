// The ONLY test that authenticates through the UI (all others attach a
// storageState). Uses stable data-testids added in the "add stable test ids"
// commit, with type-based fallbacks so it is resilient either way.

import { test, expect } from '@playwright/test';
import { ADMIN } from './support/env';

// Fresh context — no storageState.
test.use({ storageState: { cookies: [], origins: [] } });

// The UI login mechanism is browser-engine agnostic; asserting it once (chromium)
// keeps auth load — and the backend rate limiter — deterministic. Mobile viewport
// coverage is provided by the rendering suites.
test.beforeEach(({}, testInfo) => {
  test.skip(testInfo.project.name !== 'chromium', 'UI login asserted once, on chromium');
});

const email = () => '[data-testid="login-email"], input[type="email"]';
const password = () => '[data-testid="login-password"], input[type="password"]';
const submit = () => '[data-testid="login-submit"], button[type="submit"]';

test('login: rejects invalid credentials and stays on /login', async ({ page }) => {
  await page.goto('/login');
  await page.locator(email()).first().fill('nobody@openrisk.test');
  await page.locator(password()).first().fill('wrong-password');
  await page.locator(submit()).first().click();

  // Error surfaced in the form's alert + still unauthenticated. The UI defaults
  // to French, so the French copy is the one a fresh context sees (#1180).
  await expect(page.getByText(/incorrect email or password|e-mail ou mot de passe incorrect/i)).toBeVisible();
  await expect(page).toHaveURL(/\/login/);
});

test('login: valid credentials land in the app with a session', async ({ page }) => {
  await page.goto('/login');
  await page.locator(email()).first().fill(ADMIN.email);
  await page.locator(password()).first().fill(ADMIN.password);
  await page.locator(submit()).first().click();

  // Leaves /login (admin lands on the dashboard).
  await expect(page).not.toHaveURL(/\/login/, { timeout: 15_000 });
  // The credential is an HttpOnly cookie now, never a readable token; the page
  // keeps only the cached profile (#1180, see support/auth.ts).
  const cookies = await page.context().cookies();
  expect(cookies.find((c) => c.name === 'or_access')?.httpOnly, 'or_access is an HttpOnly session cookie').toBe(true);
  expect(await page.evaluate(() => localStorage.getItem('auth_token')), 'no readable token in localStorage').toBeNull();
  expect(await page.evaluate(() => localStorage.getItem('auth_user')), 'profile cached after login').toBeTruthy();
});
