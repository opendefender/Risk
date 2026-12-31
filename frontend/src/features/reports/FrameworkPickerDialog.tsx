// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Framework picker for report generation.
//
// A compliance report is per-framework, so asking for one from the Reports
// screen needs a choice. Making that choice HERE is what closes the loop: the
// Compliance tile used to answer the question by navigating to /compliance,
// whose own generate button navigated back, so the user could shuttle between
// the two screens indefinitely without producing a document.

import { Modal } from '../../shared/ds';
import { useUIStore } from '../../store/uiStore';
import { EmptyState } from '../../shared/EmptyState';
import { Btn } from '../../shared/ui';
import { ClipboardCheck } from 'lucide-react';

interface Framework {
  id: string;
  name: string;
  version?: string;
}

interface Props {
  frameworks: Framework[];
  busy?: boolean;
  onClose: () => void;
  onPick: (frameworkId: string) => void;
}

export function FrameworkPickerDialog({ frameworks, busy, onClose, onPick }: Props) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);

  return (
    <Modal
      open
      onClose={onClose}
      title={tr('Quel référentiel ?', 'Which framework?')}
      closeLabel={tr('Fermer', 'Close')}
      footer={<Btn label={tr('Annuler', 'Cancel')} onClick={onClose} />}
    >
      <div data-testid="framework-picker" className="-mx-2">
        {frameworks.length === 0 ? (
          <EmptyState
            variant="first-use"
            icon={ClipboardCheck}
            title={tr('Aucun référentiel', 'No frameworks yet')}
            description={tr(
              "Un rapport d'auto-évaluation porte sur un référentiel. Importez-en un pour pouvoir en générer.",
              'A self-assessment report covers a framework. Import one to be able to generate a report.',
            )}
            className="py-8"
          />
        ) : (
          frameworks.map((f) => (
            <button
              key={f.id}
              disabled={busy}
              onClick={() => onPick(f.id)}
              className="w-full text-left flex items-center gap-3 px-3 py-3 rounded-[10px] hover:bg-hover transition-colors disabled:opacity-60"
            >
              <div
                className="w-9 h-9 rounded-[10px] flex items-center justify-center shrink-0"
                style={{ background: 'var(--accent-soft)', color: 'var(--accent-500)' }}
              >
                <ClipboardCheck size={17} />
              </div>
              <div className="min-w-0">
                <div className="text-[13.5px] font-medium text-ink truncate">{f.name}</div>
                {f.version && <div className="text-[11.5px] text-ink-muted">{f.version}</div>}
              </div>
            </button>
          ))
        )}
      </div>
    </Modal>
  );
}
