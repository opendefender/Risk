// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// "Create your administrator account" (#1917): the first-run page of an install
// that booted without INITIAL_ADMIN_EMAIL. Public; open only while no user
// exists. The server is the authority on every refusal, this screen only
// translates each code onto the field it concerns.

import { useEffect, useId, useRef, useState } from 'react';
import { Link, useNavigate } from 'react-router';
import { toast } from 'sonner';
import { CheckCircle2, Eye, EyeOff, RefreshCw } from 'lucide-react';

import { Skeleton } from '../../shared/ds';
import { useI18n } from '../../hooks/useI18n';
import { AuthLayout } from '../auth/AuthLayout';
import { cascade, usePrefersReducedMotion } from '../auth/motion';
import { PasswordStrength } from '../auth/PasswordStrength';
import { ErrorBanner, Label } from '../auth/fields';
import { inputCls, inputStyle, primaryBtn, primaryStyle } from '../auth/formStyles';
import type { PasswordAssessment } from '../auth/authService';
import {
  SETUP_FIELDS,
  validateSetup,
  type SetupField,
  type SetupFieldErrors,
  type SetupFormValues,
} from './setupSchema';
import { classifySetupFailure, completeSetup, fetchSetupNeeded } from './setupService';

type Phase =
  { kind: 'checking' } | { kind: 'error' } | { kind: 'form' } | { kind: 'done'; email: string };

const EMPTY: SetupFormValues = {
  token: '',
  fullName: '',
  email: '',
  password: '',
  organizationName: '',
};

const FIELD_IDS: Record<SetupField, string> = {
  token: 'setup-token',
  fullName: 'setup-full-name',
  email: 'setup-email',
  password: 'setup-password',
  organizationName: 'setup-organization',
};

function FieldError({ id, message }: { id: string; message: string }) {
  return (
    <div id={id} className="text-[11.5px] mt-1.5" style={{ color: 'var(--critical)' }}>
      {message}
    </div>
  );
}

export function SetupScreen() {
  const { t, locale } = useI18n();
  const navigate = useNavigate();
  const reduced = usePrefersReducedMotion();

  const [phase, setPhase] = useState<Phase>({ kind: 'checking' });
  // Bumped by "Try again" to ask the status question once more.
  const [attempt, setAttempt] = useState(0);

  const [values, setValues] = useState<SetupFormValues>(EMPTY);
  const [fieldErrors, setFieldErrors] = useState<SetupFieldErrors>({});
  const [banner, setBanner] = useState('');
  const [show, setShow] = useState(false);
  const [busy, setBusy] = useState(false);
  const [acceptable, setAcceptable] = useState(false);
  const [serverAssessment, setServerAssessment] = useState<PasswordAssessment | null>(null);
  // Which field to focus after a refused submit; the nonce re-fires the effect
  // when the same field is refused twice in a row.
  const [focusRequest, setFocusRequest] = useState<{ field: SetupField; nonce: number } | null>(
    null,
  );
  const headingRef = useRef<HTMLHeadingElement>(null);
  const helpId = useId();

  // --- Is setup open? -------------------------------------------------------
  useEffect(() => {
    let live = true;
    fetchSetupNeeded().then(
      (needed) => {
        if (!live) return;
        if (needed) setPhase({ kind: 'form' });
        else navigate('/login', { replace: true });
      },
      () => {
        if (live) setPhase({ kind: 'error' });
      },
    );
    return () => {
      live = false;
    };
  }, [attempt, navigate]);

  useEffect(() => {
    if (!focusRequest) return;
    document.getElementById(FIELD_IDS[focusRequest.field])?.focus();
  }, [focusRequest]);

  const phaseKind = phase.kind;
  useEffect(() => {
    if (phaseKind === 'done') headingRef.current?.focus();
  }, [phaseKind]);

  const retry = () => {
    setPhase({ kind: 'checking' });
    setAttempt((n) => n + 1);
  };

  const set = (field: SetupField, value: string) => {
    setValues((v) => ({ ...v, [field]: value }));
    // Editing a field withdraws what was said about it.
    setFieldErrors((e) => (e[field] ? { ...e, [field]: undefined } : e));
    if (field === 'password') setServerAssessment(null);
  };

  const refuse = (field: SetupField, key: string) => {
    setFieldErrors({ [field]: key });
    setFocusRequest((prev) => ({ field, nonce: (prev?.nonce ?? 0) + 1 }));
  };

  const leaveToLogin = (messageKey: string) => {
    toast.info(t(messageKey));
    navigate('/login', { replace: true });
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (busy) return;
    setBanner('');

    const errors = validateSetup(values);
    const first = SETUP_FIELDS.find((f) => errors[f]);
    if (first) {
      setFieldErrors(errors);
      setFocusRequest((prev) => ({ field: first, nonce: (prev?.nonce ?? 0) + 1 }));
      return;
    }
    if (!acceptable) return refuse('password', 'setup.errors.passwordNotAcceptable');

    setFieldErrors({});
    setBusy(true);
    try {
      const created = await completeSetup({
        token: values.token.trim(),
        full_name: values.fullName.trim(),
        email: values.email.trim(),
        password: values.password,
        organization_name: values.organizationName.trim(),
        locale: locale === 'fr' ? 'fr' : 'en',
      });
      setValues(EMPTY);
      setPhase({ kind: 'done', email: created.email });
    } catch (err) {
      const failure = classifySetupFailure(err);
      switch (failure.kind) {
        case 'not_available':
          return leaveToLogin('setup.errors.notAvailable');
        case 'already_done':
          return leaveToLogin('setup.errors.alreadyDone');
        case 'token':
          refuse('token', 'setup.errors.tokenInvalid');
          break;
        case 'email':
          refuse('email', 'setup.errors.emailInvalid');
          break;
        case 'fields':
          setBanner(t('setup.errors.invalidFields'));
          break;
        case 'weak_password':
          // Show exactly what the server objected to; the browser meter cannot
          // see the breach corpus.
          if (failure.assessment) setServerAssessment(failure.assessment);
          refuse('password', 'setup.errors.passwordWeak');
          break;
        case 'request':
          setBanner(t('setup.errors.invalidRequest'));
          break;
        case 'throttled':
          setBanner(
            failure.retryAfterSeconds === null
              ? t('setup.errors.rateLimitedNoWait')
              : t('setup.errors.rateLimited', {
                  minutes: Math.max(1, Math.ceil(failure.retryAfterSeconds / 60)),
                }),
          );
          break;
        case 'unknown':
        default:
          setBanner(t('setup.errors.generic'));
          break;
      }
    } finally {
      setBusy(false);
    }
  };

  // --- Checking: a skeleton shaped like the form -----------------------------
  if (phase.kind === 'checking') {
    return (
      <AuthLayout>
        <div
          role="status"
          aria-busy="true"
          aria-label={t('setup.checking')}
          data-testid="setup-skeleton"
        >
          <Skeleton className="h-7 w-3/4 mb-3" />
          <Skeleton className="h-4 w-full mb-8" />
          {SETUP_FIELDS.map((f) => (
            <div key={f} className="mb-[15px]">
              <Skeleton className="h-3 w-1/3 mb-2" />
              <Skeleton className="h-11 w-full" />
            </div>
          ))}
        </div>
      </AuthLayout>
    );
  }

  // --- Could not ask: say so, and offer the retry ---------------------------
  if (phase.kind === 'error') {
    return (
      <AuthLayout>
        <div style={cascade(0, reduced)}>
          <h1 className="disp text-[24px] font-medium text-ink mb-1.5">
            {t('setup.statusError.title')}
          </h1>
          <p role="alert" className="text-[14px] text-ink-soft leading-relaxed mb-6">
            {t('setup.statusError.body')}
          </p>
          <button
            type="button"
            data-testid="setup-retry"
            onClick={retry}
            className={`${primaryBtn} flex items-center justify-center gap-2`}
            style={primaryStyle}
            autoFocus
          >
            <RefreshCw size={16} aria-hidden="true" />
            {t('setup.statusError.retry')}
          </button>
          <div className="text-center text-[13px] text-ink-soft mt-[18px]">
            <Link to="/login" className="font-medium">
              {t('setup.backToSignIn')}
            </Link>
          </div>
        </div>
      </AuthLayout>
    );
  }

  // --- Success ----------------------------------------------------------------
  if (phase.kind === 'done') {
    return (
      <AuthLayout>
        <div style={cascade(0, reduced)} data-testid="setup-done">
          <div
            className="w-11 h-11 rounded-[13px] flex items-center justify-center mb-4"
            style={{
              background: 'color-mix(in srgb, var(--low) 14%, transparent)',
              color: 'var(--low)',
            }}
          >
            <CheckCircle2 size={22} aria-hidden="true" />
          </div>
          <h1
            ref={headingRef}
            tabIndex={-1}
            className="disp text-[24px] font-medium text-ink mb-1.5 outline-none"
          >
            {t('setup.success.title')}
          </h1>
          <p role="status" className="text-[14px] text-ink-soft leading-relaxed mb-6">
            {t('setup.success.body', { email: phase.email })}
          </p>
          <button
            type="button"
            data-testid="setup-to-login"
            onClick={() => navigate('/login')}
            className={primaryBtn}
            style={primaryStyle}
          >
            {t('setup.success.signIn')}
          </button>
        </div>
      </AuthLayout>
    );
  }

  // --- The form -------------------------------------------------------------
  const errId = (f: SetupField) => `${FIELD_IDS[f]}-error`;
  const aria = (f: SetupField, extra?: string) => ({
    'aria-invalid': fieldErrors[f] ? true : undefined,
    'aria-describedby':
      [fieldErrors[f] ? errId(f) : '', extra ?? ''].filter(Boolean).join(' ') || undefined,
  });
  const fieldError = (f: SetupField) => {
    const key = fieldErrors[f];
    return key ? <FieldError id={errId(f)} message={t(key)} /> : null;
  };

  return (
    <AuthLayout>
      <form onSubmit={submit} noValidate>
        <div style={cascade(0, reduced)}>
          <h1 className="disp text-[24px] font-medium text-ink mb-1.5">{t('setup.title')}</h1>
          <p className="text-[14px] text-ink-soft mb-[26px] leading-relaxed">
            {t('setup.subtitle')}
          </p>
        </div>

        <div aria-live="polite">
          <ErrorBanner>{banner}</ErrorBanner>
        </div>

        <div className="mb-[15px]" style={cascade(1, reduced)}>
          <Label htmlFor={FIELD_IDS.token}>{t('setup.fields.token')}</Label>
          <input
            id={FIELD_IDS.token}
            data-testid="setup-token"
            type="password"
            autoComplete="off"
            spellCheck={false}
            autoFocus
            value={values.token}
            onChange={(e) => set('token', e.target.value)}
            className={inputCls}
            style={inputStyle(Boolean(fieldErrors.token))}
            {...aria('token', helpId)}
          />
          {fieldError('token')}
          <p id={helpId} className="text-[11.5px] text-ink-muted mt-1.5 leading-snug">
            {t('setup.fields.tokenHelp')}
          </p>
        </div>

        <div className="mb-[15px]" style={cascade(2, reduced)}>
          <Label htmlFor={FIELD_IDS.fullName}>{t('setup.fields.fullName')}</Label>
          <input
            id={FIELD_IDS.fullName}
            data-testid="setup-full-name"
            type="text"
            autoComplete="name"
            value={values.fullName}
            onChange={(e) => set('fullName', e.target.value)}
            className={inputCls}
            style={inputStyle(Boolean(fieldErrors.fullName))}
            {...aria('fullName')}
          />
          {fieldError('fullName')}
        </div>

        <div className="mb-[15px]" style={cascade(3, reduced)}>
          <Label htmlFor={FIELD_IDS.email}>{t('setup.fields.email')}</Label>
          <input
            id={FIELD_IDS.email}
            data-testid="setup-email"
            type="email"
            autoComplete="email"
            value={values.email}
            onChange={(e) => set('email', e.target.value)}
            className={inputCls}
            style={inputStyle(Boolean(fieldErrors.email))}
            {...aria('email')}
          />
          {fieldError('email')}
        </div>

        <div className="mb-[15px]" style={cascade(4, reduced)}>
          <Label htmlFor={FIELD_IDS.password}>{t('setup.fields.password')}</Label>
          <div className="relative">
            <input
              id={FIELD_IDS.password}
              data-testid="setup-password"
              type={show ? 'text' : 'password'}
              autoComplete="new-password"
              value={values.password}
              onChange={(e) => set('password', e.target.value)}
              className={inputCls}
              style={inputStyle(Boolean(fieldErrors.password))}
              {...aria('password')}
            />
            <button
              type="button"
              onClick={() => setShow((v) => !v)}
              aria-pressed={show}
              className="absolute right-2.5 top-[11px] w-[26px] h-[22px] flex items-center justify-center text-ink-muted"
              aria-label={show ? t('setup.fields.hidePassword') : t('setup.fields.showPassword')}
            >
              {show ? (
                <EyeOff size={17} aria-hidden="true" />
              ) : (
                <Eye size={17} aria-hidden="true" />
              )}
            </button>
          </div>
          {fieldError('password')}
          <PasswordStrength
            password={values.password}
            email={values.email}
            name={values.fullName}
            onVerdict={setAcceptable}
            override={serverAssessment}
          />
        </div>

        <div className="mb-[18px]" style={cascade(5, reduced)}>
          <Label htmlFor={FIELD_IDS.organizationName}>{t('setup.fields.organization')}</Label>
          <input
            id={FIELD_IDS.organizationName}
            data-testid="setup-organization"
            type="text"
            autoComplete="organization"
            value={values.organizationName}
            onChange={(e) => set('organizationName', e.target.value)}
            className={inputCls}
            style={inputStyle(Boolean(fieldErrors.organizationName))}
            {...aria('organizationName')}
          />
          {fieldError('organizationName')}
        </div>

        <div style={cascade(6, reduced)}>
          <button
            type="submit"
            data-testid="setup-submit"
            disabled={busy}
            className={primaryBtn}
            style={{ ...primaryStyle, opacity: busy ? 0.7 : 1 }}
          >
            {busy ? t('setup.submitting') : t('setup.submit')}
          </button>
        </div>
      </form>
    </AuthLayout>
  );
}

export default SetupScreen;
