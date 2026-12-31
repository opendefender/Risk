// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useQuery } from '@tanstack/react-query';
import { ownershipService, type Assignee } from '../../services/ownershipService';

const NO_MEMBERS: Assignee[] = [];

/** Prefix of every read of the member list; a new picture invalidates it. */
export const DIRECTORY_KEY = ['ownership', 'assignable'] as const;

/**
 * The organization's active members, the list the API validates assignments
 * against. One request serves every bubble on the page.
 */
export function useDirectory() {
  const q = useQuery({
    queryKey: [...DIRECTORY_KEY, 'directory'],
    queryFn: ({ signal }) => ownershipService.listAssignable({}, signal),
    staleTime: 60_000,
  });
  return { members: q.data?.users ?? NO_MEMBERS, isLoading: q.isLoading, isError: q.isError };
}
