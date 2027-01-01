// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Money display shared by the redesigned dashboard, executive and financial
// screens (#901): amounts read in millions of the tenant's display currency,
// one decimal, in the reader's number conventions ("117,2 M FCFA").

import { formatDate, formatNumber } from '../../i18n/format';
import type { LocaleCode } from '../../i18n/locales';
import type { FXReference } from './financialService';

/** The label a currency code is shown with. The CFA franc reads as FCFA. */
export function currencyLabel(code: string | undefined): string {
  if (!code || code === 'XAF') return 'FCFA';
  return code;
}

/** Converts a canonical XAF figure into the display currency. */
export function toDisplay(xaf: number, fxRateXaf: number | undefined): number {
  const rate = fxRateXaf && fxRateXaf > 0 ? fxRateXaf : 1;
  return xaf / rate;
}

/**
 * "117,2" for 117 200 000 — the figure the design prints before "M FCFA".
 * Below 0,1 M the figure keeps two significant digits ("0,015"): one decimal
 * would print an entered amount as "0,0", which reads as no exposure.
 */
export function millions(value: number, locale: LocaleCode, digits = 1): string {
  if (value !== 0 && Math.abs(value) < 1e5) {
    return formatNumber(locale, value / 1e6, { maximumSignificantDigits: 2 });
  }
  return formatNumber(locale, value / 1e6, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });
}

/** "1 EUR = 655,957 FCFA au 01/01/2026, source : …" — said wherever converted
 *  amounts need their rate. */
export function rateLine(
  t: (key: string, params?: Record<string, string | number>) => string,
  locale: LocaleCode,
  fx: FXReference,
): string {
  return t('financial.rate', {
    currency: fx.currency,
    rate: formatNumber(locale, fx.rate_xaf, { maximumFractionDigits: 6 }),
    date: fx.as_of ? formatDate(locale, fx.as_of) : '—',
    source: sourceLabel(t, fx.source),
  });
}

/** Names where a rate comes from; an unknown source is shown as is. */
function sourceLabel(t: (key: string) => string, source: string): string {
  if (source === 'static-reference') return t('financial.rateStatic');
  if (source === 'operator-configured') return t('financial.rateOperator');
  return source || '—';
}
