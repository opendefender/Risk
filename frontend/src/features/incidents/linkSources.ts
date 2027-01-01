// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Where the incident link pickers read their options (#1878, #1933): the
// declaration form and the incident sheet ask the API themselves, never a
// store some other page may or may not have filled.

import { matchesText } from '../../shared/foldText';
import { useEffect, useMemo, useState } from 'react';
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { api } from '../../lib/api';
import type { Asset } from '../../hooks/useAssetStore';
import type { Risk } from '../../hooks/useRiskStore';
import type { LinkOption } from './LinkChecklist';

/** How many risks one search asks for. The register can be far larger; the
 *  search is how the rest are reached (#1878). */
export const RISK_PAGE = 50;

/** The control list is read whole, up to the API's page ceiling. */
export const CONTROL_PAGE = 500;

async function fetchAssets(): Promise<Asset[]> {
  const { data } = await api.get<Asset[] | { items?: Asset[] }>('/assets');
  return Array.isArray(data) ? data : (data.items ?? []);
}

async function fetchRisks(q: string): Promise<{ items: Risk[]; total: number }> {
  const { data } = await api.get<Risk[] | { items?: Risk[]; total?: number }>('/risks', {
    params: { q: q || undefined, page: 1, limit: RISK_PAGE },
  });
  if (Array.isArray(data)) return { items: data, total: data.length };
  const items = data.items ?? [];
  return { items, total: data.total ?? items.length };
}

/** The tenant's internal controls: GET /compliance/internal-controls. */
export interface InternalControlOption {
  id: string;
  name: string;
}

async function fetchControls(): Promise<InternalControlOption[]> {
  const { data } = await api.get<{ data?: InternalControlOption[] }>(
    '/compliance/internal-controls',
    { params: { limit: CONTROL_PAGE } },
  );
  return data.data ?? [];
}

export function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const id = setTimeout(() => setV(value), ms);
    return () => clearTimeout(id);
  }, [value, ms]);
  return v;
}

export function useAssetsForLinks(enabled = true) {
  return useQuery({
    queryKey: ['incidents', 'link-sources', 'assets'],
    queryFn: fetchAssets,
    staleTime: 30_000,
    enabled,
  });
}

export function useRisksForLinks(search: string, enabled = true) {
  const q = useDebounced(search.trim(), 250);
  return useQuery({
    queryKey: ['incidents', 'link-sources', 'risks', q],
    queryFn: () => fetchRisks(q),
    staleTime: 30_000,
    placeholderData: keepPreviousData,
    enabled,
  });
}

export function useControlsForLinks(enabled = true) {
  return useQuery({
    queryKey: ['incidents', 'link-sources', 'controls'],
    queryFn: fetchControls,
    staleTime: 30_000,
    enabled,
  });
}

/** Filters options already in memory by a typed search. */
export function useFiltered(options: LinkOption[], search: string): LinkOption[] {
  return useMemo(() => {
    if (!search.trim()) return options;
    return options.filter((o) => matchesText(search, [o.label, o.meta ?? '']));
  }, [options, search]);
}

/**
 * Keeps the options the user ticked visible when a server search moves on, so
 * they can still be unticked; `found` comes first from the server, kept ones
 * that the search no longer returns are listed above it.
 */
export function withKept(found: LinkOption[], kept: Record<string, LinkOption>): LinkOption[] {
  const inFound = new Set(found.map((o) => o.id));
  return [...Object.values(kept).filter((o) => !inFound.has(o.id)), ...found];
}
