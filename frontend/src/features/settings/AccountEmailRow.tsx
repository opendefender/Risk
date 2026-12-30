// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Settings — the account's email address and the action to change it (#1916).
//
// The change is a request, not a write: the address only moves once the link
// sent to the NEW address is confirmed. An account that signs in through an
// identity provider has no local password to prove identity with, and its
// address belongs to the provider, so it is told so instead of being offered a
// form that can only fail (same posture as ChangePasswordCard, #850).

import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { isAxiosError } from 'axios';
import { z } from 'zod';

import { Button, Field, Input, Modal } from '../../shared/ds';
import { useI18n } from '../../hooks/useI18n';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useUIStore } from '../../store/uiStore';
import { useHasLocalPassword } from '../auth/useHasLocalPassword';
import { requestEmailChange, type ChangeEmailErrorBody } from '../auth/authService';

type T = (key: string) => string;

function schema(t: T, currentEmail: string) {
  return z
    .object({
      email: z
        .string()
        .trim()
        .min(1, t('accountEmail.emailRequired'))
        .pipe(z.string().email(t('accountEmail.emailInvalid'))),
      password: z.string().min(1, t('accountEmail.passwordRequired')),
    })
    .refine((v) => v.email.toLowerCase() !== currentEmail.trim().toLowerCase(), {
      path: ['email'],
      message: t('accountEmail.sameEmail'),
    });
}

type Values = z.infer<ReturnType<typeof schema>>;

const FORM_ID = 'change-email-form';

/** Whole minutes to wait, at least 1, from the server's retry_after seconds. */
function minutesFrom(seconds: number | undefined): number | null {
  if (typeof seconds !== 'number' || !Number.isFinite(seconds) || seconds <= 0) return null;
  return Math.max(1, Math.ceil(seconds / 60));
}

export function AccountEmailRow({ fallback }: { fallback: string }) {
  const { t } = useI18n();
  const email = useAuthStore((s) => s.user?.email) ?? '';
  const hasPassword = useHasLocalPassword();
  const [open, setOpen] = useState(false);

  const managedByIdp = hasPassword.data === false;

  return (
    <section aria-labelledby="account-email-title" data-testid="account-email-card">
      <h3 id="account-email-title" className="text-[14px] font-semibold text-ink mb-3.5">
        {t('accountEmail.section')}
      </h3>
      <div className="flex items-center gap-3 flex-wrap">
        <span className="text-[12.5px] text-ink-soft" data-testid="account-email">
          {email || fallback}
        </span>
        {!managedByIdp && (
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={() => setOpen(true)}
            data-testid="change-email-open"
          >
            {t('accountEmail.change')}
          </Button>
        )}
      </div>
      {managedByIdp && (
        <p className="text-[11.5px] text-ink-muted mt-1" data-testid="email-managed-by-idp">
          {t('accountEmail.managedByIdp')}
        </p>
      )}
      <ChangeEmailModal open={open} onClose={() => setOpen(false)} currentEmail={email} />
    </section>
  );
}

function ChangeEmailModal({
  open,
  onClose,
  currentEmail,
}: {
  open: boolean;
  onClose: () => void;
  currentEmail: string;
}) {
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const [sentTo, setSentTo] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [managedByIdp, setManagedByIdp] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<Values>({
    resolver: zodResolver(schema(t, currentEmail)),
    defaultValues: { email: '', password: '' },
  });

  const close = () => {
    onClose();
    // Forget everything once the dialog is gone: the next open starts clean and
    // the password never lingers in memory-held form state.
    reset();
    setSentTo(null);
    setFormError(null);
  };

  const onSubmit = async (v: Values) => {
    setFormError(null);
    const normalized = v.email.trim().toLowerCase();
    try {
      await requestEmailChange(normalized, v.password, lang);
      reset();
      setSentTo(normalized);
    } catch (err) {
      const body = (isAxiosError(err) ? err.response?.data : undefined) as
        ChangeEmailErrorBody | undefined;
      switch (body?.code) {
        case 'wrong_current_password':
          setError('password', { message: t('accountEmail.errWrongPassword') });
          return;
        case 'invalid_email':
          setError('email', { message: t('accountEmail.errInvalidEmail') });
          return;
        case 'same_email':
          setError('email', { message: t('accountEmail.errSameEmail') });
          return;
        case 'email_taken':
          setError('email', { message: t('accountEmail.errTaken') });
          return;
        case 'no_local_password':
          setManagedByIdp(true);
          return;
        case 'rate_limited': {
          const minutes = minutesFrom(body.retry_after);
          setFormError(
            minutes === null
              ? t('accountEmail.errRateLimitedLater')
              : t('accountEmail.errRateLimited').replace('{minutes}', String(minutes)),
          );
          return;
        }
        default:
          if (isAxiosError(err) && err.response?.status === 429) {
            setFormError(t('accountEmail.errRateLimitedLater'));
            return;
          }
          setFormError(t('accountEmail.errGeneric'));
      }
    }
  };

  const footer =
    sentTo !== null || managedByIdp ? (
      <Button type="button" variant="primary" onClick={close} data-testid="change-email-done">
        {t('accountEmail.done')}
      </Button>
    ) : (
      <>
        <Button type="button" variant="ghost" onClick={close} disabled={isSubmitting}>
          {t('accountEmail.cancel')}
        </Button>
        <Button
          type="submit"
          form={FORM_ID}
          variant="primary"
          disabled={isSubmitting}
          data-testid="change-email-submit"
        >
          {isSubmitting ? t('accountEmail.submitting') : t('accountEmail.submit')}
        </Button>
      </>
    );

  return (
    <Modal
      open={open}
      onClose={close}
      title={t('accountEmail.title')}
      subtitle={sentTo === null && !managedByIdp ? t('accountEmail.subtitle') : undefined}
      size="sm"
      footer={footer}
      dismissable={!isSubmitting}
      closeLabel={t('accountEmail.close')}
    >
      {managedByIdp ? (
        <p className="text-[13px] text-ink-soft" data-testid="email-managed-by-idp-modal">
          {t('accountEmail.managedByIdp')}
        </p>
      ) : sentTo !== null ? (
        <div role="status" aria-live="polite" data-testid="change-email-sent">
          <p className="text-[14px] font-semibold text-ink mb-1.5">{t('accountEmail.sentTitle')}</p>
          <p className="text-[13px] text-ink-soft leading-relaxed mb-2">
            {t('accountEmail.sentBody').replace('{email}', () => sentTo)}
          </p>
          <p className="text-[12.5px] text-ink-muted leading-relaxed">
            {t('accountEmail.sentUnchanged')}
          </p>
        </div>
      ) : (
        <form
          id={FORM_ID}
          onSubmit={handleSubmit(onSubmit)}
          noValidate
          className="grid gap-4"
          aria-busy={isSubmitting}
        >
          <div aria-live="polite">
            {formError && (
              <p
                role="alert"
                className="text-[12.5px] text-danger-text"
                data-testid="change-email-error"
              >
                {formError}
              </p>
            )}
          </div>
          <div className="text-[12.5px]">
            <div className="text-ink-muted">{t('accountEmail.current')}</div>
            <div className="text-ink">{currentEmail}</div>
          </div>
          <Field
            label={t('accountEmail.newEmail')}
            required
            message={errors.email?.message}
            status={errors.email ? 'invalid' : 'default'}
          >
            <Input {...register('email')} type="email" autoComplete="email" inputMode="email" />
          </Field>
          <Field
            label={t('accountEmail.password')}
            required
            message={errors.password?.message}
            status={errors.password ? 'invalid' : 'default'}
          >
            <Input {...register('password')} type="password" autoComplete="current-password" />
          </Field>
        </form>
      )}
    </Modal>
  );
}
