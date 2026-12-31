// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** The server's code for an account that has not confirmed its address (#1869). */
export const EMAIL_NOT_CONFIRMED = 'EMAIL_NOT_CONFIRMED';

/**
 * Whether a refusal means "confirm your address first". Exports are requested as
 * blobs, and then the error body arrives as one too, so it is read when needed.
 */
export async function isEmailNotConfirmed(
  response: { status?: number; data?: unknown } | undefined,
): Promise<boolean> {
  if (response?.status !== 403 || !response.data) return false;
  let data: unknown = response.data;
  if (data instanceof Blob) {
    try {
      data = JSON.parse(await data.text());
    } catch {
      return false;
    }
  }
  return (data as { code?: unknown } | null)?.code === EMAIL_NOT_CONFIRMED;
}
