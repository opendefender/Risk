// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { useI18n } from '../hooks/useI18n';
import { AlertDialog } from './ds';
import { registerGuard } from './unsavedGuards';

interface Options {
  /** Saves the form as it is. Resolves to false when it could not: the reader
   *  then stays on the form. Leave it out when the form cannot be saved as is. */
  onSave?: () => Promise<boolean>;
  /** Closes the host window. A page change can keep the page that holds it (the
   *  address of a panel, a filter): the window must still go. */
  close?: () => void;
}

interface UnsavedChangesGuard {
  /** Closes the host window: at once when nothing would be lost, else after the
   *  reader has agreed. Give it to Escape, the scrim, the cross and "Cancel". */
  leave: (close: () => void) => void;
  /** Call it once saved, before the page change that follows. */
  disarm: () => void;
  /** Render it beside the form, outside of it. */
  dialog: ReactNode;
}

/**
 * Asks before typed work is lost (#833): on a page change, on closing the tab,
 * and on closing the window that holds the form.
 *
 *   const guard = useUnsavedChangesGuard(isOpen && isDirty, { close });
 *   <Modal onClose={() => guard.leave(close)}>…</Modal>
 *   {guard.dialog}
 */
export function useUnsavedChangesGuard(
  dirty: boolean,
  { onSave, close: closeHost }: Options = {},
): UnsavedChangesGuard {
  const { t } = useI18n();
  const armed = useRef(false);
  const exits = useRef<{ leave: () => void; stay: () => void } | null>(null);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    armed.current = dirty;
  }, [dirty]);

  const ask = useCallback((leave: () => void, stay: () => void) => {
    exits.current?.stay();
    exits.current = { leave, stay };
    setOpen(true);
  }, []);

  const host = useRef(closeHost);
  useEffect(() => {
    host.current = closeHost;
  });

  useEffect(
    () =>
      registerGuard({
        armed: () => armed.current,
        ask: (go, stay) =>
          ask(() => {
            host.current?.();
            go();
          }, stay),
      }),
    [ask],
  );

  useEffect(() => {
    if (!dirty) return;
    // The browser writes this question itself, in its own words.
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (armed.current) e.preventDefault();
    };
    window.addEventListener('beforeunload', onBeforeUnload);
    return () => window.removeEventListener('beforeunload', onBeforeUnload);
  }, [dirty]);

  const disarm = useCallback(() => {
    armed.current = false;
  }, []);

  const leave = useCallback(
    (close: () => void) => {
      if (armed.current) ask(close, () => {});
      else close();
    },
    [ask],
  );

  const settle = (how: 'leave' | 'stay') => {
    const exit = exits.current;
    exits.current = null;
    setOpen(false);
    exit?.[how]();
  };

  const saveAndLeave = async () => {
    const exit = exits.current;
    setSaving(true);
    let saved = false;
    try {
      saved = (await onSave?.()) ?? false;
    } finally {
      setSaving(false);
      // "Keep editing" pressed meanwhile (the network can be gone for a while):
      // the reader stays, saved or not.
      if (exits.current === exit) settle(saved ? 'leave' : 'stay');
    }
  };

  const discard = { label: t('common.unsaved.discard'), onClick: () => settle('leave') };
  const save = { label: t('common.unsaved.saveAndLeave'), onClick: () => void saveAndLeave() };
  const main = onSave ? save : discard;

  return {
    leave,
    disarm,
    dialog: (
      <AlertDialog
        open={open}
        confirmLoading={saving}
        tone={onSave ? 'default' : 'destructive'}
        title={t('common.unsaved.title')}
        description={t('common.unsaved.description')}
        cancelLabel={t('common.unsaved.keep')}
        onCancel={() => settle('stay')}
        confirmLabel={main.label}
        onConfirm={main.onClick}
        alternative={onSave ? discard : undefined}
      />
    ),
  };
}
