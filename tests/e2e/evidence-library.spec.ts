// #1924: a file added from the evidence library must come back byte for byte.
//
// The library posted its FormData under the API client's JSON content type, so
// axios turned the form into JSON and the file into `{}`. The API answered 400
// and no file could be saved. Handler tests send correct multipart themselves,
// so only a browser driving the real screen sees this.

import { createHash, randomBytes } from 'node:crypto';
import fs from 'node:fs';
import { test, expect, type Page } from '@playwright/test';
import { authFileFor, SEED_IDS_FILE } from './support/env';

test.use({ storageState: authFileFor('admin') });

const sha256 = (bytes: Buffer) => createHash('sha256').update(bytes).digest('hex');

async function openRecordDialog(page: Page) {
  await page.goto('/compliance/evidence', { waitUntil: 'domcontentloaded' });
  await page
    .getByRole('button', { name: /^(Enregistrer une preuve|Record evidence)$/ })
    .first()
    .click({ timeout: 20_000 });
  const dialog = page.getByRole('dialog', { name: /Enregistrer une preuve|Record evidence/ });
  await expect(dialog).toBeVisible();
  return dialog;
}

const createResponse = (page: Page) =>
  page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/api/v1/evidence' && r.request().method() === 'POST',
  );

test('a PDF added from the library downloads back identical', async ({ page }) => {
  // Random bytes after the PDF header: a text-only body would survive an
  // encoding mistake that corrupts a real file. Exactly 15 MB, the size the
  // dialog promises to accept.
  const header = Buffer.from('%PDF-1.4\n');
  const pdf = Buffer.concat([header, randomBytes(15 * 1024 * 1024 - header.length)]);
  const title = `E2E evidence ${Date.now()}-${randomBytes(3).toString('hex')}`;

  const dialog = await openRecordDialog(page);
  await dialog.getByPlaceholder(/Rapport de test|Penetration test/).fill(title);
  await dialog
    .locator('input[type="file"]')
    .setInputFiles({ name: 'proof.pdf', mimeType: 'application/pdf', buffer: pdf });

  const created = createResponse(page);
  await dialog.getByRole('button', { name: /^(Enregistrer|Save)$/ }).click();
  const response = await created;
  expect(response.status(), await response.text()).toBe(201);
  expect(response.request().headers()['content-type']).toMatch(/^multipart\/form-data; ?boundary=/);
  await expect(dialog).toBeHidden();

  const row = page.getByRole('row').filter({ hasText: title });
  await expect(row).toBeVisible();
  const downloading = page.waitForEvent('download');
  await row.getByTitle(/^(Télécharger|Download)$/).click();
  const download = await downloading;

  expect(download.suggestedFilename()).toBe('proof.pdf');
  expect(sha256(fs.readFileSync(await download.path()))).toBe(sha256(pdf));
});

test('several files dropped together are each recorded', async ({ page }) => {
  const stamp = `${Date.now()}-${randomBytes(3).toString('hex')}`;
  const names = [`drop-a-${stamp}.txt`, `drop-b-${stamp}.txt`];

  const dialog = await openRecordDialog(page);
  const dataTransfer = await page.evaluateHandle((files) => {
    const dt = new DataTransfer();
    for (const name of files) dt.items.add(new File([`proof ${name}`], name, { type: 'text/plain' }));
    return dt;
  }, names);
  await dialog.getByTestId('evidence-dropzone').dispatchEvent('drop', { dataTransfer });
  await expect(dialog.getByTestId('evidence-file')).toHaveCount(2);

  await dialog.getByRole('button', { name: /^(Enregistrer|Save)$/ }).click();
  await expect(dialog).toBeHidden();
  for (const name of names) {
    await expect(page.getByRole('row').filter({ hasText: name })).toBeVisible();
  }
});

test('a file added from a control is saved, and an unsupported one explains why', async ({ page }) => {
  const name = `control-${Date.now()}-${randomBytes(3).toString('hex')}.txt`;
  const { frameworkId } = JSON.parse(fs.readFileSync(SEED_IDS_FILE, 'utf8'));
  await page.goto(`/compliance/frameworks/${frameworkId}`, { waitUntil: 'domcontentloaded' });
  await page.getByTitle(/^(Gérer les preuves|Manage evidence)$/).first().click({ timeout: 20_000 });

  await page.locator('input[type="file"]').setInputFiles([
    { name, mimeType: 'text/plain', buffer: Buffer.from(`proof ${name}`) },
    { name: 'program.exe', mimeType: 'application/pdf', buffer: Buffer.from([0x4d, 0x5a, 0, 1, 2, 3]) },
  ]);
  await page.getByRole('button', { name: /^(Enregistrer|Save)$/ }).click();

  const rows = page.getByTestId('evidence-file');
  await expect(rows.filter({ hasText: name })).toHaveAttribute('data-status', 'done');
  await expect(rows.filter({ hasText: 'program.exe' })).toContainText(
    /Ce type de fichier n'est pas accepté|This file type is not accepted/,
  );
  await page.getByRole('button', { name: /^(Retirer|Remove) program\.exe$/ }).click();
  await expect(rows).toHaveCount(0);
  await expect(page.getByText(name)).toBeVisible();
});

test('evidence without a file is still recorded', async ({ page }) => {
  const title = `E2E evidence link ${Date.now()}-${randomBytes(3).toString('hex')}`;

  const dialog = await openRecordDialog(page);
  await dialog.getByPlaceholder(/Rapport de test|Penetration test/).fill(title);
  await dialog.getByPlaceholder('https://…').fill('https://example.org/policy');

  const created = createResponse(page);
  await dialog.getByRole('button', { name: /^(Enregistrer|Save)$/ }).click();
  const response = await created;
  expect(response.status(), await response.text()).toBe(201);
  expect(response.request().headers()['content-type']).toContain('application/json');

  await expect(page.getByRole('row').filter({ hasText: title })).toBeVisible();
});
