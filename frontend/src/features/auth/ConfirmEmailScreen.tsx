// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Landing page of the link mailed to the NEW address (#1916).
//
// Public, like /reset-password: the link is opened in whatever browser the
// mailbox lives in, signed in or not. The token is single use, so the POST fires
// exactly once per mount lifetime (a ref survives React's strict-mode effect
// replay; a second call would answer invalid_token and overwrite a success).
// On success the server has already cleared this browser's cookies and ended
// every session, so the client forgets the session too.

import { useEffect, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router';
import axios from 'axios';
import { CheckCircle2, MailWarning } from 'lucide-react';

import { useUIStore } from '../../store/uiStore';
import { useI18n } from '../../hooks/useI18n';
import { useAuthStore } from '../../hooks/useAuthStore';
import { SkeletonRows } from '../../shared/ui';
import { AuthLayout } from './AuthLayout';
import { cascade, usePrefersReducedMotion } from './motion';
import { primaryBtn, primaryStyle } from './formStyles';
import { confirmEmailChange, type ConfirmEmailErrorBody } from './authService';

type Outcome =
  | { kind: 'loading' }
  | { kind: 'success'; email: string; sessionsRevoked: boolean }
  | { kind: 'invalid' }
  | { kind: 'taken' }
  | { kind: 'error' };

export function ConfirmEmailScreen() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const logout = useAuthStore((s) => s.logout);
  const reduced = usePrefersReducedMotion();

  const token = (params.get('token') ?? '').trim();
  const [outcome, setOutcome] = useState<Outcome>({ kind: 'loading' });
  const fired = useRef(false);

  useEffect(() => {
    if (!token || fired.current) return;
    fired.current = true;
    confirmEmailChange(token, lang).then(
      (res) => {
        // The cookies are gone server-side; drop the in-memory session too.
        logout();
        setOutcome({
          kind: 'success',
          email: res.email,
          sessionsRevoked: res.sessions_revoked !== false,
        });
      },
      (err: unknown) => {
        const body = (axios.isAxiosError(err) ? err.response?.data : undefined) as
          ConfirmEmailErrorBody | undefined;
        switch (body?.code) {
          case 'invalid_token':
            setOutcome({ kind: 'invalid' });
            return;
          case 'email_taken':
            setOutcome({ kind: 'taken' });
            return;
          default:
            setOutcome({ kind: 'error' });
        }
      },
    );
    // Fires once per token; `lang` and `logout` are read at that moment.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  const view: Outcome | { kind: 'missing' } = token ? outcome : { kind: 'missing' };

  let title: string;
  let body: string;
  let tone: 'ok' | 'warn' = 'warn';
  switch (view.kind) {
    case 'success':
      title = t('accountEmail.confirm.successTitle');
      body = t(
        view.sessionsRevoked
          ? 'accountEmail.confirm.successBody'
          : 'accountEmail.confirm.successBodyNoRevoke',
      ).replace('{email}', () => view.email);
      tone = 'ok';
      break;
    case 'invalid':
      title = t('accountEmail.confirm.invalidTitle');
      body = t('accountEmail.confirm.invalidBody');
      break;
    case 'taken':
      title = t('accountEmail.confirm.takenTitle');
      body = t('accountEmail.confirm.takenBody');
      break;
    case 'missing':
      title = t('accountEmail.confirm.missingTitle');
      body = t('accountEmail.confirm.missingBody');
      break;
    case 'error':
      title = t('accountEmail.confirm.errorTitle');
      body = t('accountEmail.confirm.errorBody');
      break;
    case 'loading':
    default:
      return (
        <AuthLayout>
          <div
            role="status"
            aria-live="polite"
            aria-busy="true"
            data-testid="confirm-email-loading"
          >
            <p className="text-[14px] text-ink-soft mb-4">{t('accountEmail.confirm.loading')}</p>
            <SkeletonRows rows={3} height={28} />
          </div>
        </AuthLayout>
      );
  }

  return (
    <AuthLayout>
      <div style={cascade(0, reduced)} role="status" aria-live="polite">
        <div
          className="w-11 h-11 rounded-[13px] flex items-center justify-center mb-4"
          style={{
            background: `color-mix(in srgb, var(${tone === 'ok' ? '--low' : '--high'}) 14%, transparent)`,
            color: `var(${tone === 'ok' ? '--low' : '--high'})`,
          }}
        >
          {tone === 'ok' ? (
            <CheckCircle2 size={22} aria-hidden="true" />
          ) : (
            <MailWarning size={22} aria-hidden="true" />
          )}
        </div>
        <h1
          className="disp text-[24px] font-medium text-ink mb-1.5"
          data-testid="confirm-email-title"
        >
          {title}
        </h1>
        <p className="text-[14px] text-ink-soft leading-relaxed mb-6">{body}</p>
        <button
          type="button"
          data-testid="confirm-email-cta"
          onClick={() => navigate(tone === 'ok' ? '/login' : '/settings', { replace: true })}
          className={primaryBtn}
          style={primaryStyle}
        >
          {tone === 'ok'
            ? t('accountEmail.confirm.signIn')
            : t('accountEmail.confirm.backToSettings')}
        </button>
      </div>
    </AuthLayout>
  );
}

export default ConfirmEmailScreen;
