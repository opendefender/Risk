// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useCallback, useRef, useState, type ReactNode } from 'react';
import { useI18n } from '../hooks/useI18n';
import { AlertDialog } from './ds';

export interface ConfirmRequest {
  title: string;
  /** What will happen, in one sentence. */
  description?: string;
  /** Repeats the verb of the title. */
  confirmLabel: string;
}

/**
 * Asks before something is removed (#1948), in place of the browser's own box.
 *
 *   const { ask, dialog } = useConfirm();
 *   if (!(await ask({ title, confirmLabel }))) return;
 *
 * Render `dialog` anywhere in the component.
 */
export function useConfirm(): {
  ask: (request: ConfirmRequest) => Promise<boolean>;
  dialog: ReactNode;
} {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [request, setRequest] = useState<ConfirmRequest | null>(null);
  const answer = useRef<((yes: boolean) => void) | null>(null);

  const ask = useCallback((next: ConfirmRequest) => {
    answer.current?.(false);
    setRequest(next);
    setOpen(true);
    return new Promise<boolean>((resolve) => {
      answer.current = resolve;
    });
  }, []);

  const settle = (yes: boolean) => {
    answer.current?.(yes);
    answer.current = null;
    setOpen(false);
  };

  return {
    ask,
    dialog: request && (
      <AlertDialog
        open={open}
        tone="destructive"
        title={request.title}
        description={request.description}
        confirmLabel={request.confirmLabel}
        cancelLabel={t('common.cancel')}
        onCancel={() => settle(false)}
        onConfirm={() => settle(true)}
      />
    ),
  };
}
