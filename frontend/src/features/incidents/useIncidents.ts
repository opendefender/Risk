// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// React Query hooks for the incident register. Mutations invalidate both the
// list and the stats so the KPI header and the table stay in sync.

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useQuery, useMutation, useQueryClient, keepPreviousData } from '@tanstack/react-query';
import { riskService } from '../../services/riskService';
import {
  incidentService,
  type CreateIncidentInput,
  type IncidentListParams,
  type UpdateIncidentInput,
  type UpdateIncidentLinksInput,
  type Incident,
  type PostMortemInput,
  type PostMortemView,
  type CreateIncidentActionInput,
  type IncidentActionStatus,
  type DowngradeRequestInput,
  type DowngradeDecisionInput,
} from './incidentService';

const INCIDENTS_KEY = ['incidents'];
const STATS_KEY = ['incidents', 'stats'];

export function useIncidentStats() {
  return useQuery({
    queryKey: STATS_KEY,
    queryFn: () => incidentService.stats(),
  });
}

export function useIncident(id: number | undefined) {
  return useQuery({
    queryKey: [...INCIDENTS_KEY, 'detail', id],
    queryFn: () => incidentService.get(id as number),
    enabled: !!id,
  });
}

/**
 * Replaces an incident's links from its sheet (#1933). Optimistic: the sheet
 * shows the new lists at once, and the previous detail comes back if the
 * server refuses.
 */
export function useUpdateIncidentLinks(id: number) {
  const qc = useQueryClient();
  const detailKey = [...INCIDENTS_KEY, 'detail', id];
  return useMutation({
    mutationFn: (input: UpdateIncidentLinksInput) => incidentService.updateLinks(id, input),
    onMutate: async (input) => {
      await qc.cancelQueries({ queryKey: detailKey });
      const previous = qc.getQueryData<Incident>(detailKey);
      if (previous) {
        qc.setQueryData<Incident>(detailKey, {
          ...previous,
          risk_ids: input.risk_ids ?? previous.risk_ids,
          asset_ids: input.asset_ids ?? previous.asset_ids,
          control_ids: input.control_ids ?? previous.control_ids,
        });
      }
      return { previous };
    },
    onError: (_err, _input, ctx) => {
      if (ctx?.previous) qc.setQueryData(detailKey, ctx.previous);
    },
    onSuccess: (fresh) => {
      qc.setQueryData(detailKey, fresh);
    },
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: INCIDENTS_KEY });
    },
  });
}

/**
 * Asks for, and decides, a severity downgrade (#1964). Not optimistic: an
 * approval that shows and then vanishes would be read as given.
 */
export function useSeverityDowngrade(id: number) {
  const qc = useQueryClient();
  const onSettled = () => qc.invalidateQueries({ queryKey: INCIDENTS_KEY });
  const request = useMutation({
    mutationFn: (input: DowngradeRequestInput) => incidentService.requestDowngrade(id, input),
    onSettled,
  });
  const decide = useMutation({
    mutationFn: (input: DowngradeDecisionInput) => incidentService.decideDowngrade(id, input),
    onSettled,
  });
  return { request, decide };
}

export function useIncidentTimeline(id: number | undefined) {
  return useQuery({
    queryKey: [...INCIDENTS_KEY, 'timeline', id],
    queryFn: () => incidentService.timeline(id as number),
    enabled: !!id,
  });
}

/**
 * The incident's response actions — the War Room's task board (W0-05 / D7).
 *
 * The endpoints are tenant-scoped server-side (the service checks ownsIncident
 * before every read and write), so this needs no guard of its own beyond the
 * incident id.
 */
export function useIncidentActions(id: number | undefined) {
  const qc = useQueryClient();
  const key = [...INCIDENTS_KEY, 'actions', id];

  const query = useQuery({
    queryKey: key,
    queryFn: () => incidentService.actions(id as number),
    enabled: !!id,
  });

  // Deliberately NOT optimistic. Everywhere else in the app an optimistic
  // update is right, because a failed mutation rolls back within a frame and
  // the user is still looking at the screen. A War Room task board is read
  // during an incident as the record of who is doing what — a row that appears
  // and silently vanishes on a failed write is the kind of thing people act on.
  // The list reflects what the server stored.
  const create = useMutation({
    mutationFn: (input: CreateIncidentActionInput) =>
      incidentService.createAction(id as number, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: key });
    },
  });

  const setStatus = useMutation({
    mutationFn: ({ actionId, status }: { actionId: number; status: IncidentActionStatus }) =>
      incidentService.setActionStatus(id as number, actionId, status),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: key });
    },
  });

  return {
    actions: query.data ?? [],
    isLoading: query.isLoading,
    isError: query.isError,
    refetch: query.refetch,
    create,
    setStatus,
  };
}

export function useIncidents(params: IncidentListParams = {}) {
  const queryClient = useQueryClient();

  const query = useQuery({
    queryKey: [...INCIDENTS_KEY, params],
    queryFn: () => incidentService.list(params),
    placeholderData: keepPreviousData,
  });

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: INCIDENTS_KEY });
    // STATS_KEY is a subkey of INCIDENTS_KEY, so the prefix match above already
    // covers it — kept explicit for readability.
    queryClient.invalidateQueries({ queryKey: STATS_KEY });
  };

  const createIncident = useMutation({
    mutationFn: (input: CreateIncidentInput) => incidentService.create(input),
    onSettled: invalidate,
  });

  const updateIncident = useMutation({
    mutationFn: ({ id, input }: { id: number; input: UpdateIncidentInput }) =>
      incidentService.update(id, input),
    onSettled: invalidate,
  });

  const deleteIncident = useMutation({
    mutationFn: (id: number) => incidentService.remove(id),
    onSettled: invalidate,
  });

  return useMemo(
    () => ({
      incidents: query.data?.incidents ?? [],
      total: query.data?.total ?? 0,
      isLoading: query.isLoading,
      error: query.error,
      // Surfaced so the register can offer a retry instead of an empty state.
      isError: query.isError,
      refetch: query.refetch,
      createIncident,
      updateIncident,
      deleteIncident,
    }),
    [query, createIncident, updateIncident, deleteIncident],
  );
}

// ---------------------------------------------------------------------------
// Provenance + post-mortem
// ---------------------------------------------------------------------------

export function useIncidentOrigins() {
  return useQuery({
    queryKey: ['incidents', 'origins'],
    queryFn: incidentService.origins,
    staleTime: 5 * 60 * 1000,
  });
}

export function usePostMortem(id: number | null) {
  return useQuery({
    queryKey: ['incidents', 'post-mortem', id],
    queryFn: () => incidentService.getPostMortem(id as number),
    enabled: id != null,
  });
}

export function usePostMortemMutations(id: number | null) {
  const qc = useQueryClient();
  // Publishing can change whether the incident may be closed, so both the review
  // and the incident itself are refreshed.
  const invalidate = () => {
    void qc.invalidateQueries({ queryKey: ['incidents', 'post-mortem', id] });
    void qc.invalidateQueries({ queryKey: ['incidents'] });
  };

  const save = useMutation({
    mutationFn: (input: PostMortemInput) => incidentService.savePostMortem(id as number, input),
    onSettled: invalidate,
  });
  const publish = useMutation({
    mutationFn: () => incidentService.publishPostMortem(id as number),
    onSettled: invalidate,
  });
  return { save, publish };
}

/**
 * The risks an incident is linked to, with their titles — the only risks a
 * corrective action may name (#1941). A risk that cannot be read (deleted,
 * or the request failed) keeps its id so the choice stays visible.
 */
export function useLinkedRisks(riskIds: readonly string[]) {
  // One query over the whole list rather than useQueries: useQueries is not
  // used anywhere else, and importing it pushed react-query's preloaded chunk
  // past the 180 KB initial budget (#1941). A risk that fails to load is
  // simply left without a title.
  const { data } = useQuery({
    queryKey: ['risks', 'titles', [...riskIds].sort()],
    queryFn: async () => {
      const settled = await Promise.allSettled(riskIds.map((rid) => riskService.getRisk(rid)));
      const titles: Record<string, string> = {};
      settled.forEach((r, i) => {
        if (r.status === 'fulfilled' && r.value?.title) titles[riskIds[i]] = r.value.title;
      });
      return titles;
    },
    enabled: riskIds.length > 0,
    staleTime: 5 * 60 * 1000,
  });
  return riskIds.map((rid) => ({ id: rid, title: data?.[rid] ?? null }));
}

export type AutosaveState =
  | { kind: 'idle' }
  | { kind: 'saving' }
  | { kind: 'saved'; at: Date }
  | { kind: 'invalid'; message: string }
  | { kind: 'error'; message: string };

export const POST_MORTEM_AUTOSAVE_MS = 1200;

function serverReason(e: unknown): string | null {
  return (e as { response?: { data?: { error?: string } } } | null)?.response?.data?.error ?? null;
}

/**
 * Autosaves a post-mortem draft (#1941).
 *
 * An edit marks the draft dirty and (re)starts a debounce; when it fires the
 * draft is validated, then sent with PUT /incidents/:id/post-mortem. One
 * request at a time: an edit made while a save is in flight is sent once it
 * returns. A failed save is not retried in a loop — the next edit, or
 * `saveNow`, tries again. Leaving the page with a dirty draft flushes it.
 *
 * The answer only refreshes the review's own cache entry (the closure
 * checklist reads it); the incident register is not refetched on every save.
 */
export function usePostMortemAutosave(
  id: number,
  form: PostMortemInput | null,
  enabled: boolean,
  validate: (f: PostMortemInput) => string | null,
  /** Called when the flush on leaving the page could not save the draft. */
  onLostOnLeave?: () => void,
) {
  const qc = useQueryClient();
  const [state, setState] = useState<AutosaveState>({ kind: 'idle' });
  const latest = useRef<PostMortemInput | null>(form);
  const lastSent = useRef<string | null>(null);
  const dirty = useRef(false);
  const inFlight = useRef<Promise<boolean> | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const validateRef = useRef(validate);
  const enabledRef = useRef(enabled);
  const mounted = useRef(true);

  const onLostRef = useRef(onLostOnLeave);

  useEffect(() => {
    validateRef.current = validate;
    enabledRef.current = enabled;
    onLostRef.current = onLostOnLeave;
  }, [validate, enabled, onLostOnLeave]);

  const store = useCallback(
    (view: PostMortemView) => qc.setQueryData(['incidents', 'post-mortem', id], view),
    [qc, id],
  );

  // Sends the latest draft. Resolves true when the server holds it.
  const send = useCallback(async (): Promise<boolean> => {
    if (inFlight.current) {
      await inFlight.current;
    }
    const draft = latest.current;
    if (!draft || !enabledRef.current) return false;
    const invalid = validateRef.current(draft);
    if (invalid) {
      if (mounted.current) setState({ kind: 'invalid', message: invalid });
      return false;
    }
    const snapshot = JSON.stringify(draft);
    dirty.current = false;
    if (mounted.current) setState({ kind: 'saving' });
    const run = (async () => {
      try {
        const view = await incidentService.savePostMortem(id, draft);
        lastSent.current = snapshot;
        store(view);
        if (mounted.current) setState({ kind: 'saved', at: new Date() });
        return true;
      } catch (e) {
        dirty.current = true;
        if (mounted.current) setState({ kind: 'error', message: serverReason(e) ?? '' });
        return false;
      }
    })();
    inFlight.current = run;
    const ok = await run;
    inFlight.current = null;
    return ok;
  }, [id, store]);

  const schedule = useCallback(() => {
    const arm = () => {
      if (timer.current) clearTimeout(timer.current);
      timer.current = setTimeout(() => {
        timer.current = null;
        void send().then((ok) => {
          // An edit landed while the request was out: send it too.
          if (ok && dirty.current) arm();
        });
      }, POST_MORTEM_AUTOSAVE_MS);
    };
    arm();
  }, [send]);

  useEffect(() => {
    latest.current = form;
    if (!form || !enabled) return;
    const snapshot = JSON.stringify(form);
    // The first form is what the server already holds: nothing to save.
    if (lastSent.current === null) {
      lastSent.current = snapshot;
      return;
    }
    if (snapshot === lastSent.current) return;
    dirty.current = true;
    schedule();
  }, [form, enabled, schedule]);

  // Warn before a reload or a closed tab drops an unsent edit.
  useEffect(() => {
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (!dirty.current) return;
      e.preventDefault();
    };
    window.addEventListener('beforeunload', onBeforeUnload);
    return () => window.removeEventListener('beforeunload', onBeforeUnload);
  }, []);

  // Leaving the page (in-app navigation) flushes a dirty draft.
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
      if (timer.current) clearTimeout(timer.current);
      // The page is gone, so its status line cannot say a flush failed or was
      // refused by validation: tell the user rather than drop the edit silently.
      if (dirty.current)
        void send().then((ok) => {
          if (!ok) onLostRef.current?.();
        });
    };
  }, [send]);

  /** Cancels the debounce and saves now — before publishing, or on retry. */
  const saveNow = useCallback(async () => {
    if (timer.current) {
      clearTimeout(timer.current);
      timer.current = null;
    }
    dirty.current = true;
    return send();
  }, [send]);

  return { state, saveNow };
}
