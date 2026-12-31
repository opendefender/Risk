// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The countries offered in onboarding and on the risk model screen (#1781).

export const COUNTRIES = [
  { code: 'CM', fr: 'Cameroun', en: 'Cameroon', currency: 'XAF', timezone: 'Africa/Douala' },
  { code: 'SN', fr: 'Sénégal', en: 'Senegal', currency: 'XOF', timezone: 'Africa/Dakar' },
  {
    code: 'CI',
    fr: "Côte d'Ivoire",
    en: "Côte d'Ivoire",
    currency: 'XOF',
    timezone: 'Africa/Abidjan',
  },
  { code: 'GA', fr: 'Gabon', en: 'Gabon', currency: 'XAF', timezone: 'Africa/Libreville' },
  { code: 'CG', fr: 'Congo', en: 'Congo', currency: 'XAF', timezone: 'Africa/Brazzaville' },
  { code: 'BJ', fr: 'Bénin', en: 'Benin', currency: 'XOF', timezone: 'Africa/Porto-Novo' },
  {
    code: 'BF',
    fr: 'Burkina Faso',
    en: 'Burkina Faso',
    currency: 'XOF',
    timezone: 'Africa/Ouagadougou',
  },
  { code: 'ML', fr: 'Mali', en: 'Mali', currency: 'XOF', timezone: 'Africa/Bamako' },
  { code: 'TG', fr: 'Togo', en: 'Togo', currency: 'XOF', timezone: 'Africa/Lome' },
  { code: 'FR', fr: 'France', en: 'France', currency: 'EUR', timezone: 'Europe/Paris' },
  { code: 'BE', fr: 'Belgique', en: 'Belgium', currency: 'EUR', timezone: 'Europe/Brussels' },
  { code: 'MA', fr: 'Maroc', en: 'Morocco', currency: 'MAD', timezone: 'Africa/Casablanca' },
  { code: 'TN', fr: 'Tunisie', en: 'Tunisia', currency: 'TND', timezone: 'Africa/Tunis' },
  { code: 'DZ', fr: 'Algérie', en: 'Algeria', currency: 'DZD', timezone: 'Africa/Algiers' },
  {
    code: 'US',
    fr: 'États-Unis',
    en: 'United States',
    currency: 'USD',
    timezone: 'America/New_York',
  },
  { code: 'CA', fr: 'Canada', en: 'Canada', currency: 'CAD', timezone: 'America/Toronto' },
];

/**
 * The country to preselect, from what the browser already tells every site: its
 * time zone first, then the region of its languages. No geolocation is asked
 * (#1923). '' when neither names a country of the list.
 *
 * The time zone comes first because a laptop set to French (France) is common in
 * Douala, while its clock is set to Douala.
 */
export function guessCountry(
  timeZone: string = Intl.DateTimeFormat().resolvedOptions().timeZone,
  languages: readonly string[] = navigator.languages ?? [],
): string {
  const byZone = COUNTRIES.find((c) => c.timezone === timeZone);
  if (byZone) return byZone.code;
  for (const tag of languages) {
    const region = tag.split('-').find((part, i) => i > 0 && /^[A-Za-z]{2}$/.test(part));
    const known = region && COUNTRIES.find((c) => c.code === region.toUpperCase());
    if (known) return known.code;
  }
  return '';
}
