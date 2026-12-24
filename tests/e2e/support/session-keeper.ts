// Keeps a persona's storageState file valid for as long as the run lasts.
//
// An access token lives 15 minutes (AccessTokenTTL, backend/internal/auth/token.go)
// and global-setup used to sign the admin in once. Any run longer than that then
// handed every later test an expired cookie: the first page renewed it in its own
// context, which spent the refresh token in the file, and every page after it
// replayed a spent token and was signed out. From minute 15 on, the tests that
// needed the session failed three times over, which carried the nightly past its
// time limit (#1180).
//
// The keeper renews through /auth/refresh rather than signing in again: a sign-in
// spends a TOTP step, and the backend refuses a step already used, so a periodic
// one would collide with the specs that sign in as the same admin.

import fs from 'node:fs';
import type { APIRequestContext } from '@playwright/test';
import { API_URL } from './env';

/** Well under the 15-minute access lifetime: a test never starts with less than ten left. */
const RENEW_EVERY_MS = 5 * 60_000;

/**
 * A failed request's message goes on to list its headers, session cookies
 * included, and the job log is public: keep its first line only.
 */
export const reason = (e: unknown) => (e as Error).message.split('\n')[0];

/** Replaces the file in one step, so a test never reads half of it. */
export function writeStateFile(file: string, state: unknown) {
  const tmp = `${file}.tmp`;
  fs.writeFileSync(tmp, JSON.stringify(state, null, 2));
  fs.renameSync(tmp, file);
}

/** Rotates the session `ctx` holds and writes its new cookies to `file`. */
export async function renewStateFile(ctx: APIRequestContext, file: string) {
  const csrf = (await ctx.storageState()).cookies.find((c) => c.name === 'or_csrf')?.value ?? '';
  const res = await ctx.post(`${API_URL}/auth/refresh`, { data: {}, headers: { 'X-CSRF-Token': csrf } });
  if (!res.ok()) throw new Error(`refresh answered ${res.status()} ${await res.text()}`);
  const state = JSON.parse(fs.readFileSync(file, 'utf8')) as { cookies: unknown };
  // The cached profile (localStorage) is unchanged; only the cookies move on.
  writeStateFile(file, { ...state, cookies: (await ctx.storageState()).cookies });
}

/**
 * Renews `file` every five minutes until the returned function is called.
 *
 * `signIn` is the way back when the session is refused, for example because a
 * page renewed it first: it must leave `ctx` signed in and rewrite `file`.
 */
export function keepSessionFresh(ctx: APIRequestContext, file: string, signIn: () => Promise<void>): () => Promise<void> {
  let running: Promise<void> = Promise.resolve();
  const tick = async () => {
    try {
      await renewStateFile(ctx, file);
    } catch (e) {
      console.warn(`[session-keeper] ${reason(e)}; signing in again`);
      try {
        await signIn();
      } catch (again) {
        console.error(`[session-keeper] sign-in failed, retrying in five minutes: ${reason(again)}`);
      }
    }
  };
  const timer = setInterval(() => {
    running = running.then(tick);
  }, RENEW_EVERY_MS);
  return async () => {
    clearInterval(timer);
    await running;
  };
}
