// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { isAxiosError } from 'axios';

import { useI18n } from '../../hooks/useI18n';
import { useUIStore } from '../../store/uiStore';
import { EMAIL_VERIFIED_KEY, resendVerification } from './emailVerification';

/** The "send it again" action, shared by the banner and the link's page. */
export function useResendVerification() {
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => resendVerification(lang),
    onSuccess: (status) => {
      if (status === 'confirmed') queryClient.setQueryData(EMAIL_VERIFIED_KEY, true);
    },
  });

  let message: string | null = null;
  if (mutation.isSuccess) {
    message = t(mutation.data === 'sent' ? 'verifyEmail.sent' : 'verifyEmail.already');
  } else if (mutation.isError) {
    const limited = isAxiosError(mutation.error) && mutation.error.response?.status === 429;
    message = t(limited ? 'verifyEmail.rateLimited' : 'verifyEmail.sendFailed');
  }
  return {
    send: () => mutation.mutate(),
    sending: mutation.isPending,
    failed: mutation.isError,
    message,
  };
}
