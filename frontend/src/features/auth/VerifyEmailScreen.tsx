// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Landing page of the link mailed at sign-up (#1869).
//
// Public, like /confirm-email: the mailbox may live in a browser with no
// session. Unlike an address change it ends no session, so somebody signed in
// here simply carries on.

import { useEffect, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router';
import { useQueryClient } from '@tanstack/react-query';
import { isAxiosError } from 'axios';
import { CheckCircle2, MailWarning } from 'lucide-react';

import { useAuthStore } from '../../hooks/useAuthStore';
import { useI18n } from '../../hooks/useI18n';
import { SkeletonRows } from '../../shared/ui';
import { useUIStore } from '../../store/uiStore';
import { AuthLayout } from './AuthLayout';
import { EMAIL_VERIFIED_KEY, useEmailVerified, verifyEmail } from './emailVerification';
import { primaryBtn, primaryStyle } from './formStyles';
import { cascade, usePrefersReducedMotion } from './motion';
import { useResendVerification } from './useResendVerification';

type Outcome = 'loading' | 'success' | 'invalid' | 'error';

export function VerifyEmailScreen() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const signedIn = useAuthStore((s) => s.isAuthenticated);
  const queryClient = useQueryClient();
  const reduced = usePrefersReducedMotion();
  const resend = useResendVerification();

  const token = (params.get('token') ?? '').trim();
  const [outcome, setOutcome] = useState<Outcome>(token ? 'loading' : 'invalid');
  // Single use: a second POST (strict mode replays effects) would answer
  // invalid_token and overwrite the success.
  const fired = useRef(false);

  useEffect(() => {
    if (!token || fired.current) return;
    fired.current = true;
    verifyEmail(token, lang).then(
      () => {
        setOutcome('success');
        void queryClient.invalidateQueries({ queryKey: EMAIL_VERIFIED_KEY });
      },
      (err: unknown) => {
        const code = isAxiosError<{ code?: string }>(err) ? err.response?.data?.code : undefined;
        setOutcome(code === 'invalid_token' ? 'invalid' : 'error');
      },
    );
    // Once per token; `lang` is read at that moment.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  // Opening a used link a second time is the common way here, and the address is
  // confirmed by then: say that instead of offering a mail that would not come.
  const verified = useEmailVerified(signedIn && outcome === 'invalid');
  const done = outcome === 'success' || (outcome === 'invalid' && verified.data === true);

  if (outcome === 'loading' || (outcome === 'invalid' && verified.isLoading)) {
    return (
      <AuthLayout>
        <div role="status" aria-live="polite" aria-busy="true" data-testid="verify-email-loading">
          <p className="text-[14px] text-ink-soft mb-4">{t('verifyEmail.screen.loading')}</p>
          <SkeletonRows rows={3} height={28} />
        </div>
      </AuthLayout>
    );
  }

  let title = t('verifyEmail.screen.errorTitle');
  let body = t('verifyEmail.screen.errorBody');
  if (done) {
    title = t('verifyEmail.screen.successTitle');
    body = t('verifyEmail.screen.successBody');
  } else if (outcome === 'invalid') {
    title = t('verifyEmail.screen.invalidTitle');
    body = t(signedIn ? 'verifyEmail.screen.invalidBody' : 'verifyEmail.screen.invalidSignedOut');
  }
  const canResend = signedIn && !done;
  const colour = `var(${done ? '--low' : '--high'})`;

  return (
    <AuthLayout>
      <div style={cascade(0, reduced)}>
        <div role="status" aria-live="polite">
          <div
            className="w-11 h-11 rounded-[13px] flex items-center justify-center mb-4"
            style={{
              background: `color-mix(in srgb, ${colour} 14%, transparent)`,
              color: colour,
            }}
          >
            {done ? (
              <CheckCircle2 size={22} aria-hidden="true" />
            ) : (
              <MailWarning size={22} aria-hidden="true" />
            )}
          </div>
          <h1
            className="disp text-[24px] font-medium text-ink mb-1.5"
            data-testid="verify-email-title"
          >
            {title}
          </h1>
          <p className="text-[14px] text-ink-soft leading-relaxed mb-6">{body}</p>
        </div>
        {canResend ? (
          <>
            <button
              type="button"
              data-testid="verify-email-resend"
              onClick={resend.send}
              disabled={resend.sending}
              className={primaryBtn}
              style={primaryStyle}
            >
              {t(resend.sending ? 'verifyEmail.sending' : 'verifyEmail.resend')}
            </button>
            <p
              role={resend.failed ? 'alert' : 'status'}
              data-testid="verify-email-message"
              className={`text-[13px] mt-3 ${resend.failed ? 'text-danger-text' : 'text-ink-soft'}`}
            >
              {resend.message}
            </p>
          </>
        ) : (
          <button
            type="button"
            data-testid="verify-email-cta"
            onClick={() => navigate(signedIn ? '/' : '/login', { replace: true })}
            className={primaryBtn}
            style={primaryStyle}
          >
            {t(signedIn ? 'verifyEmail.screen.continue' : 'verifyEmail.screen.signIn')}
          </button>
        )}
      </div>
    </AuthLayout>
  );
}

export default VerifyEmailScreen;
