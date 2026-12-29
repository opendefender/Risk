// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Danger zone (spec §6): the hardened organization erasure. Unlike a bare delete
// button, this flow forces a full export first, exact-name confirmation, an MFA
// code (for enrolled admins), and shows the 30-day cancelable grace window with a
// running countdown. Nothing is destroyed synchronously.

import { useFormat, useI18n } from '../../hooks/useI18n';
import { useState } from 'react';
import { toast } from 'sonner';
import { AlertTriangle, Download } from 'lucide-react';
import { useAuthStore } from '../../hooks/useAuthStore';
import { orgDeletionService } from '../../services/entitlementService';
import { Button, Field, Input } from '../../shared/ds';
import { useOrgDeletion, useRequestOrgDeletion, useCancelOrgDeletion } from './useEntitlements';

export function DangerZonePanel() {
  const fmt = useFormat();
  const { t } = useI18n();
  const user = useAuthStore((s) => s.user);
  const orgName = user?.org_name ?? '';
  const { data: state } = useOrgDeletion();
  const request = useRequestOrgDeletion();
  const cancelDeletion = useCancelOrgDeletion();

  const [confirmName, setConfirmName] = useState('');
  const [mfaCode, setMfaCode] = useState('');
  const [reason, setReason] = useState('');

  const nameOk = confirmName.trim() === orgName.trim() && orgName !== '';

  const submit = async () => {
    try {
      await request.mutateAsync({ confirmName, mfaCode, reason });
      toast.success(t('dangerZone.scheduled'));
      setConfirmName('');
      setMfaCode('');
    } catch (e: unknown) {
      const err = e as { response?: { data?: { error?: string; code?: string } } };
      const code = err.response?.data?.code;
      toast.error(
        code === 'mfa_required'
          ? t('dangerZone.mfaBad')
          : code === 'name_mismatch'
            ? t('dangerZone.nameBad')
            : (err.response?.data?.error ?? t('dangerZone.failed')),
      );
    }
  };

  const cancel = async () => {
    try {
      await cancelDeletion.mutateAsync();
      toast.success(t('dangerZone.cancelled'));
    } catch {
      toast.error(t('dangerZone.cancelFailed'));
    }
  };

  if (state?.pending) {
    return (
      <div className="or-card px-[22px] py-5">
        <h2 className="flex items-center gap-2 text-[14px] font-medium text-danger-text mb-2">
          <AlertTriangle size={17} aria-hidden="true" /> {t('dangerZone.pendingTitle')}
        </h2>
        <p className="text-[13px] text-ink-soft leading-relaxed mb-4 max-w-[62ch]">
          {t('dangerZone.pendingBody', {
            name: orgName,
            date: state.scheduled_purge_at ? fmt.date(state.scheduled_purge_at) : '',
          })}{' '}
          {state.days_remaining !== undefined && (
            <strong className="font-medium text-ink">
              {t('dangerZone.daysLeft', { count: state.days_remaining })}
            </strong>
          )}
        </p>
        <Button variant="primary" onClick={cancel} disabled={cancelDeletion.isPending}>
          {t('dangerZone.cancel')}
        </Button>
      </div>
    );
  }

  return (
    <div className="grid gap-4 items-start xl:grid-cols-2">
      <div className="or-card px-[22px] py-5 flex flex-wrap items-center justify-between gap-4">
        <div className="flex-1 min-w-[240px]">
          <h2 className="text-[14px] font-medium text-ink mb-1">{t('dangerZone.exportTitle')}</h2>
          <p className="text-[12.5px] text-ink-soft max-w-[60ch]">{t('dangerZone.exportAbout')}</p>
        </div>
        {/* A link: it downloads. Drawn like the secondary button. */}
        <a
          href={orgDeletionService.exportUrl}
          className="inline-flex items-center gap-2 h-9 px-4 rounded-full border border-border-control text-[13px] font-medium text-ink hover:bg-surface-3 transition-colors"
        >
          <Download size={15} aria-hidden="true" /> {t('dangerZone.export')}
        </a>
      </div>

      <div data-testid="delete-org" className="or-card px-[22px] py-5">
        <h2 className="text-[14px] font-medium text-danger-text mb-1">{t('dangerZone.title')}</h2>
        <p className="text-[12.5px] text-ink-soft leading-relaxed mb-5 max-w-[62ch]">
          {t('dangerZone.deleteNotice', { days: 30 })}
        </p>
        <div className="grid gap-4 max-w-[440px]">
          <Field label={t('dangerZone.confirmName', { name: orgName })}>
            <Input
              data-testid="delete-org-confirm-name"
              value={confirmName}
              onChange={(e) => setConfirmName(e.target.value)}
              autoComplete="off"
            />
          </Field>
          <Field label={t('dangerZone.mfa')} description={t('dangerZone.mfaHint')}>
            <Input
              value={mfaCode}
              onChange={(e) => setMfaCode(e.target.value)}
              inputMode="numeric"
              autoComplete="one-time-code"
            />
          </Field>
          <Field label={t('dangerZone.reason')}>
            <Input value={reason} onChange={(e) => setReason(e.target.value)} />
          </Field>
          <div>
            <Button
              data-testid="delete-org-submit"
              variant="destructive"
              onClick={submit}
              disabled={!nameOk || request.isPending}
            >
              {t('dangerZone.submit')}
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}
