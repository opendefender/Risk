// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The onboarding source of the "To do" queue (#1333).

import { useUIStore } from '../../../store/uiStore';
import { useActivationState, useCelebrateActivation } from '../../onboarding/useActivation';

/**
 * What the queue needs to know about onboarding: the state to show a row for
 * (null when there is none: finished, hidden, or no steps) and whether it could
 * be read. A list the member has hidden neither loads nor fails on screen.
 */
export function useOnboardingQueueItem() {
  const lang = useUIStore((s) => s.lang);
  // #438 criterion 15: the user may close this list.
  //
  // This is the POST-TUNNEL checklist, and it is the opposite surface from the
  // tunnel, which has no dismiss at all (criterion 1). Do not collapse the two:
  // the tunnel blocks the app until it is finished, this one is a nudge on a
  // dashboard the user has already earned.
  //
  // The preference is per user per device and lives in the UI store. It is NOT
  // sent to the server: activation state is a server fact, but "I do not want to
  // look at this list" is not activation state, and writing it there would make
  // hiding it a mutation of the tenant's activation record.
  const hidden = useUIStore((s) => s.checklistHidden);
  const { data, isLoading, isError, refetch } = useActivationState();

  // The celebration is driven by the server's `celebrate` flag, once per step
  // per user. It runs whether or not there is a row to show.
  useCelebrateActivation(data, lang);

  // Completion is a server fact and stores nothing: a finished list stays gone
  // on every device on its own.
  const open = !hidden && !!data && data.steps.some((s) => !s.completed);

  return {
    state: open ? data : null,
    isLoading: !hidden && isLoading,
    isError: !hidden && isError,
    retry: () => void refetch(),
  };
}
