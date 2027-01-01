// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Shown on every page until the sign-up address is confirmed (#1869). It says
// what is held back and offers the two ways out: another link, or another
// address when the first one was mistyped. Not dismissible: it goes away once
// the address is confirmed.
//
// While the state is loading or could not be read it shows nothing. "Confirm
// your address" would be a guess, and the server refuses on its own.

import { useNavigate } from 'react-router';
import { MailWarning } from 'lucide-react';

import { Button } from '../../shared/ds';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useI18n } from '../../hooks/useI18n';
import { useEmailVerified } from './emailVerification';
import { useResendVerification } from './useResendVerification';

export function VerifyEmailBanner() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const email = useAuthStore((s) => s.user?.email) ?? '';
  const verified = useEmailVerified();
  const { send, sending, failed, message } = useResendVerification();

  if (verified.data !== false) return null;

  return (
    <section
      data-testid="verify-email-banner"
      aria-label={t('verifyEmail.region')}
      className="shrink-0 w-full flex flex-wrap items-center justify-center gap-x-3 gap-y-1 px-4 py-2 text-[12.5px] text-ink"
      style={{
        background: 'color-mix(in srgb, var(--medium) 14%, transparent)',
        borderBottom: '1px solid color-mix(in srgb, var(--medium) 34%, transparent)',
      }}
    >
      <MailWarning size={15} strokeWidth={2} aria-hidden="true" />
      <span>{t('verifyEmail.banner').replace('{email}', () => email)}</span>
      <Button
        variant="soft"
        size="sm"
        onClick={send}
        disabled={sending}
        data-testid="verify-email-resend"
      >
        {t(sending ? 'verifyEmail.sending' : 'verifyEmail.resend')}
      </Button>
      <Button variant="ghost" size="sm" onClick={() => navigate('/settings/profile')}>
        {t('verifyEmail.fixAddress')}
      </Button>
      <span
        role={failed ? 'alert' : 'status'}
        className={failed ? 'text-danger-text' : 'text-ink-soft'}
        data-testid="verify-email-message"
      >
        {message}
      </span>
    </section>
  );
}

export default VerifyEmailBanner;
