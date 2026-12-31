// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The controls of a risk that does not exist yet: they are kept in the form and
// linked once the risk is created. A risk that exists links in one click, see
// LinkControl.
//
// Importing a framework opens a drawer OVER the form, which is never unmounted:
// a half-written risk is still there on the way back. Linking stays optional;
// forcing it would only teach people to pick the first entry in the list.

import { X } from 'lucide-react';
import { useI18n } from '../../hooks/useI18n';
import { ControlPicker } from './ControlPicker';
import { mappingKey, type MappingDraft } from './controlSearch';

export type { MappingDraft };

interface Props {
  value: MappingDraft[];
  onChange: (next: MappingDraft[]) => void;
  /** The risk's own words, for the suggestions. */
  about: string;
  /** Opens the framework-import drawer without unmounting the form. */
  onImportFramework?: () => void;
  disabled?: boolean;
}

export function ComplianceMappingField({
  value,
  onChange,
  about,
  onImportFramework,
  disabled,
}: Props) {
  const { t } = useI18n();
  const taken = new Set(value.map(mappingKey));

  return (
    <div className="space-y-2">
      {value.length > 0 ? (
        <div className="flex flex-wrap gap-1.5">
          {value.map((m) => (
            <span
              key={mappingKey(m)}
              className="inline-flex h-7 items-center gap-1.5 rounded-lg bg-surface-3 pl-2.5 pr-1 text-xs text-ink-soft"
            >
              {m.label}
              <button
                type="button"
                onClick={() => onChange(value.filter((x) => x !== m))}
                disabled={disabled}
                aria-label={t('controlLink.detach', { label: m.label })}
                className="grid size-6 place-items-center rounded-md text-ink-muted hover:text-ink"
              >
                <X size={12} aria-hidden="true" />
              </button>
            </span>
          ))}
        </div>
      ) : null}
      <ControlPicker
        about={about}
        taken={taken}
        onPick={(draft) => onChange([...value, draft])}
        onImportFramework={onImportFramework}
        disabled={disabled}
      />
      <p className="m-0 text-xs text-ink-muted">{t('controlLink.optional')}</p>
    </div>
  );
}
