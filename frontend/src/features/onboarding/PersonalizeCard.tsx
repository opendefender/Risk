// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The accent colour picker of Settings › My profile. A choice applies at once
// and stays on this device (data-variant, store/uiStore).

import { Check } from 'lucide-react';

import { useI18n } from '../../hooks/useI18n';
import { useUIStore } from '../../store/uiStore';
import { ACCENT_PRESETS, ACCENT_SWATCH } from '../../shared/accentPresets';

export function PersonalizeCard() {
  const { t } = useI18n();
  const variant = useUIStore((s) => s.variant);
  const setVariant = useUIStore((s) => s.setVariant);

  return (
    <fieldset className="m-0 p-0 border-0">
      <legend className="p-0 text-[14px] font-medium text-ink">{t('accent.title')}</legend>
      <p className="mt-1 mb-4 text-[12.5px] text-ink-soft">{t('accent.about')}</p>
      <div className="flex flex-wrap gap-x-2 gap-y-3">
        {ACCENT_PRESETS.map((key) => {
          const active = variant === key;
          return (
            <label
              key={key}
              className="w-[92px] flex flex-col items-center gap-1.5 cursor-pointer text-[12.5px]"
            >
              <input
                type="radio"
                name="accent"
                value={key}
                checked={active}
                onChange={() => setVariant(key)}
                data-testid={`accent-${key}`}
                className="peer sr-only"
              />
              <span
                aria-hidden="true"
                className="w-9 h-9 rounded-full flex items-center justify-center text-(--surface-2) peer-focus-visible:outline-2 peer-focus-visible:outline-offset-4 peer-focus-visible:outline-accent"
                style={{
                  background: ACCENT_SWATCH[key],
                  boxShadow: active
                    ? `0 0 0 2px var(--surface-2), 0 0 0 4px ${ACCENT_SWATCH[key]}`
                    : undefined,
                }}
              >
                {active && <Check size={17} strokeWidth={2.5} />}
              </span>
              <span className={active ? 'text-ink font-medium' : 'text-ink-soft'}>
                {t(`accent.${key}`)}
              </span>
            </label>
          );
        })}
      </div>
    </fieldset>
  );
}
