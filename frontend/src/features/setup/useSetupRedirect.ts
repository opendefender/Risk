// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// While the install has no administrator, sign-in has nobody to sign in as
// (#1917). The sign-in and register screens ask once whether setup is open and
// send the visitor to /setup if so. Fails open: if the question cannot be
// answered, the visitor stays where they are. Deliberately not asked from any
// authenticated page.

import { useEffect } from 'react';
import { useNavigate } from 'react-router';

import { fetchSetupNeeded } from './setupService';

export function useSetupRedirect(): void {
  const navigate = useNavigate();
  useEffect(() => {
    let live = true;
    const ask = async () => {
      try {
        if ((await fetchSetupNeeded()) && live) navigate('/setup', { replace: true });
      } catch {
        // Fail open: the sign-in form is already usable.
      }
    };
    void ask();
    return () => {
      live = false;
    };
    // One question per mount; navigate is stable for the lifetime of the router.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
}
