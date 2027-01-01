// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useEffect, useRef, useState } from 'react';
import type { z } from 'zod';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { draftKey, loadDrafts, newDraftId, putDraft, removeDraft, type Draft } from './formDrafts';

interface FormDraftOptions<T extends object> {
  /** Which form this is. Drafts of one form are never offered in another. */
  form: string;
  schema: z.ZodType<T>;
  /** What the form holds now. */
  content: T;
  /** Whether it differs from what the form opened with, or from what is saved. */
  dirty: boolean;
  /** The save is on its way: leaving now is not leaving work behind. */
  saving: boolean;
  /** Said when the form goes away unfinished. */
  keptMessage: string;
  /** Puts a draft back in the form. */
  restore: (content: T) => void;
}

/**
 * Keeps an unfinished form and offers it back (#1966, #2036). It is written at
 * every change, so a reload loses nothing; the person is told when the form goes
 * away, however it does.
 */
export function useFormDraft<T extends object>(options: FormDraftOptions<T>) {
  const { form, schema, content, dirty, restore } = options;
  const { t } = useI18n();
  // Fixed at opening: what was typed for one organization is never written under
  // the next one.
  const [key] = useState(() => draftKey(form));
  const [id, setId] = useState(newDraftId);
  // The latest is offered until it is resumed or deleted.
  const [earlier, setEarlier] = useState(() => loadDrafts(key, schema));
  const offered: Draft<T> | null = earlier[0] ?? null;

  const latest = useRef({ ...options, id, notKept: '' });
  const settled = useRef(false);
  const gone = useRef(false);
  useEffect(() => {
    latest.current = { ...options, id, notKept: t('drafts.notKept') };
  });

  const write = () => {
    const now = latest.current;
    if (key !== draftKey(now.form)) return false;
    return putDraft(key, { ...now.content, id: now.id, savedAt: new Date().toISOString() });
  };

  const snapshot = JSON.stringify(content);
  useEffect(() => {
    if (!dirty) {
      removeDraft(key, id);
      return;
    }
    settled.current = false;
    write();
    // The snapshot holds everything the draft is made of.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [snapshot, dirty, id, key]);

  /** Says what became of the work. Once, and only when some is left behind. */
  const announce = () => {
    const now = latest.current;
    if (settled.current || !now.dirty || now.saving) return;
    // Signed out, or in another organization: the draft is gone on purpose.
    if (key !== draftKey(now.form)) return;
    settled.current = true;
    if (write()) toast.info(now.keptMessage);
    else toast.error(now.notKept);
  };
  useEffect(
    () => {
      gone.current = false;
      return () => {
        gone.current = true;
        announce();
      };
    },
    // Only when the form goes away; `announce` reads the latest state by itself.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [],
  );

  return {
    offered,
    resume: () => {
      if (!offered) return;
      // The form goes on as that draft. What was already typed here stays kept
      // under its own id, and is offered next time.
      setId(offered.id);
      setEarlier([]);
      restore(offered);
    },
    discard: () => {
      if (!offered) return;
      removeDraft(key, offered.id);
      setEarlier(earlier.slice(1));
    },
    announce,
    /**
     * The save was refused. True when the person had already left: they are told
     * here where the work is, and the form must not say it is still on screen.
     */
    failedAfterLeaving: (reason: string): boolean => {
      if (!gone.current) return false;
      const now = latest.current;
      if (key !== draftKey(now.form)) return true;
      toast.error(reason || t('drafts.saveFailed'), {
        description: write() ? now.keptMessage : now.notKept,
      });
      return true;
    },
    /** The work is saved, even if the person left before the answer came. */
    clear: () => {
      settled.current = true;
      removeDraft(key, latest.current.id);
    },
  };
}
