// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The self-service billing page (spec §3): current plan, usage vs limits, the
// price table for the tenant's region (PPP), 14-day no-card trial, plan change,
// cancellation, invoices — plus the opt-in telemetry consent. Reads the real
// entitlements/billing endpoints; the backend enforces every gate.

import { type BoundFormatters } from '../../i18n';
import { useI18n } from '../../hooks/useI18n';
import { Switch } from '../../shared/ds';
import { useState } from 'react';
import { toast } from 'sonner';
import { Check, BadgeCheck } from 'lucide-react';
import {
  useEntitlements,
  useBilling,
  useStartTrial,
  useCheckout,
  useCancelSubscription,
  useTelemetry,
  useSetTelemetry,
} from './useEntitlements';
import type { PlanKey, Price, ResolvedPlanKey } from '../../services/entitlementService';

const PLANS: PlanKey[] = ['free', 'pro', 'business', 'enterprise'];
const PLAN_LABEL: Record<ResolvedPlanKey, string> = {
  free: 'Free',
  pro: 'Pro',
  business: 'Business',
  enterprise: 'Enterprise',
  self_hosted: 'Self-hosted',
};
/** Catalogue keys under `billing.highlight`, in display order. */
const PLAN_HIGHLIGHTS: Record<PlanKey, string[]> = {
  // D-078: Free uses almost everything, in small quantities.
  free: ['freeUsers', 'freeFrameworks', 'freeRules', 'freeScore', 'freeSupport'],
  pro: ['proUsers', 'proFrameworks', 'proRules', 'proAi', 'proSupport'],
  business: [
    'businessUsers',
    'businessFrameworks',
    'businessCti',
    'businessSla',
    'businessSupport',
  ],
  enterprise: ['enterpriseUsers', 'enterpriseOrgs', 'enterpriseSla', 'enterpriseSupport'],
};

type Translate = ReturnType<typeof useI18n>['t'];

function formatPrice(p: Price | undefined, fmt: BoundFormatters, t: Translate): string {
  if (!p) return '—';
  if (p.custom) return t('billing.custom');
  if (p.amount === 0) return t('billing.freePrice');
  const price = fmt.currency(p.amount, {
    currency: p.currency,
    // Whole euro amounts read "29 €", not "29,00 €".
    fractionDigits: Number.isInteger(p.amount) ? 0 : undefined,
  });
  return t('billing.perMonth', { price });
}

export function BillingPanel() {
  const { t, fmt } = useI18n();
  const { data: ent, isLoading } = useEntitlements();
  const { data: billing } = useBilling();
  const startTrial = useStartTrial();
  const checkout = useCheckout();
  const cancel = useCancelSubscription();

  const [busyPlan, setBusyPlan] = useState<PlanKey | null>(null);

  if (isLoading || !ent) {
    return <div className="h-40 rounded-[16px] or-skeleton" />;
  }

  const currentPlan = ent.plan;
  const region = ent.region;
  const sub = billing?.subscription ?? null;
  const providers = billing?.configured_providers ?? [];

  const act = async (plan: PlanKey) => {
    setBusyPlan(plan);
    try {
      if (plan === currentPlan) return;
      if (plan === 'enterprise') {
        window.location.href = 'mailto:sales@openrisk.io?subject=OpenDefender Risk Enterprise';
        return;
      }
      if (plan === 'free') {
        // #1037: change-plan is operator-only; a tenant ends its plan by cancelling.
        await cancel.mutateAsync();
        toast.success(t('billing.cancelled'));
        return;
      }
      // Paid plan: trial if never subscribed, otherwise checkout when a provider
      // is configured, otherwise start the trial as a graceful fallback.
      if (!sub) {
        await startTrial.mutateAsync({ plan, region });
        toast.success(t('billing.trialStarted', { plan: PLAN_LABEL[plan], count: ent.trial_days }));
        return;
      }
      if (providers.length > 0) {
        const session = await checkout.mutateAsync({ plan, region });
        window.location.href = session.url;
        return;
      }
      // #1037 / D-136: no provider, so a paid plan is not purchasable here. The
      // server no longer lets a tenant switch plan; point to the OpenRisk team.
      toast.info(t('billing.viaTeam', { plan: PLAN_LABEL[plan] }));
      window.location.href = `mailto:sales@openrisk.io?subject=OpenDefender Risk ${PLAN_LABEL[plan]}`;
    } catch (e: unknown) {
      // Never surface the backend string: it is English and not meant for tenants.
      const status = (e as { response?: { status?: number } }).response?.status;
      toast.error(
        plan === 'free' && status === 400
          ? t('billing.nothingToCancel')
          : t('billing.changeFailed'),
      );
    } finally {
      setBusyPlan(null);
    }
  };

  return (
    <div className="space-y-6">
      {/* Current plan + trial */}
      <div className="or-card p-5">
        <div className="flex items-center justify-between flex-wrap gap-3">
          <div>
            <div className="text-[12px] text-ink-soft">{t('billing.current')}</div>
            <div className="disp text-[24px] font-medium text-ink flex items-center gap-2">
              {PLAN_LABEL[currentPlan]}
              {sub?.status === 'trialing' && ent.trial?.active && (
                <span
                  className="text-[11px] font-medium px-2 py-0.5 rounded-full text-accent"
                  style={{ background: 'color-mix(in srgb,var(--accent) 14%,transparent)' }}
                >
                  {t('billing.trialLeft', { count: ent.trial.days_left })}
                </span>
              )}
              {sub?.cancel_at_period_end && (
                <span
                  className="text-[11px] font-medium px-2 py-0.5 rounded-full"
                  style={{
                    color: 'var(--medium)',
                    background: 'color-mix(in srgb,var(--medium) 14%,transparent)',
                  }}
                >
                  {t('billing.cancelScheduled')}
                </span>
              )}
            </div>
          </div>
          {sub &&
            sub.status !== 'canceled' &&
            !sub.cancel_at_period_end &&
            currentPlan !== 'free' && (
              <button
                onClick={async () => {
                  try {
                    await cancel.mutateAsync();
                    toast.success(t('billing.cancelled'));
                  } catch {
                    toast.error(t('billing.cancelFailed'));
                  }
                }}
                className="h-9 px-4 rounded-full text-[13px] font-medium"
                style={{ border: '1px solid var(--border)', color: 'var(--ink-soft)' }}
              >
                {t('billing.cancel')}
              </button>
            )}
        </div>
        {providers.length === 0 && (
          <div className="mt-3 text-[12.5px] text-ink-soft">{t('billing.noProvider')}</div>
        )}
      </div>

      {/* Usage vs limits */}
      <div className="or-card p-5">
        <div className="text-[13px] font-medium text-ink mb-3">{t('billing.usage')}</div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          {Object.entries(ent.limits).map(([key, l]) => {
            const unlimited = l.limit < 0;
            const pct = unlimited
              ? 0
              : Math.min(100, Math.round((l.used / Math.max(1, l.limit)) * 100));
            const near = !unlimited && pct >= 80;
            return (
              <div key={key}>
                <div className="flex justify-between text-[12.5px] mb-1">
                  <span className="text-ink-soft">{t(`billing.limit.${key}`, key)}</span>
                  <span className="font-medium text-ink">
                    {l.used} {unlimited ? '/ ∞' : `/ ${l.limit}`}
                  </span>
                </div>
                <div
                  className="h-2 rounded-full overflow-hidden"
                  style={{ background: 'var(--border)' }}
                >
                  <div
                    className="h-full rounded-full transition-[width]"
                    style={{
                      width: `${unlimited ? 6 : pct}%`,
                      background: near ? 'var(--high)' : 'var(--accent)',
                    }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      </div>

      {/* Plan comparison */}
      <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
        {PLANS.map((plan) => {
          const isCurrent = plan === currentPlan;
          const price = ent.prices[plan];
          return (
            <div
              key={plan}
              className="rounded-[16px] p-5 flex flex-col"
              style={{
                background: 'var(--bg-elev)',
                border: `1px solid ${plan === 'pro' ? 'var(--accent)' : 'var(--border)'}`,
              }}
            >
              <div className="flex items-center gap-1.5">
                <span className="disp text-[18px] font-medium text-ink">{PLAN_LABEL[plan]}</span>
                {plan === 'pro' && <BadgeCheck size={14} className="text-accent" />}
              </div>
              <div className="text-[12px] text-ink-soft mb-2">{t(`billing.pitch.${plan}`)}</div>
              <div className="disp text-[20px] font-medium text-ink mb-3">
                {formatPrice(price, fmt, t)}
              </div>
              <ul className="space-y-1.5 mb-4 flex-1">
                {PLAN_HIGHLIGHTS[plan].map((h) => (
                  <li key={h} className="flex items-start gap-1.5 text-[12.5px] text-ink-soft">
                    <Check size={13} className="mt-0.5 shrink-0 text-accent" />{' '}
                    {t(`billing.highlight.${h}`)}
                  </li>
                ))}
              </ul>
              <button
                disabled={isCurrent || busyPlan !== null || (plan === 'free' && !sub)}
                onClick={() => act(plan)}
                className="h-9 rounded-full text-[13px] font-medium transition disabled:opacity-50 disabled:pointer-events-none"
                style={
                  isCurrent
                    ? { border: '1px solid var(--border)', color: 'var(--ink-soft)' }
                    : { background: 'var(--accent-solid)', color: 'var(--fg-on-solid)' }
                }
              >
                {isCurrent
                  ? t('billing.current')
                  : plan === 'enterprise'
                    ? t('billing.contact')
                    : plan === 'free'
                      ? t('billing.downgrade')
                      : !sub
                        ? t('billing.trial', { count: ent.trial_days })
                        : providers.length === 0
                          ? t('billing.contact')
                          : t('billing.choose', { plan: PLAN_LABEL[plan] })}
              </button>
            </div>
          );
        })}
      </div>

      {/* Invoices */}
      {billing && billing.invoices.length > 0 && (
        <div className="or-card p-5">
          <div className="text-[13px] font-medium text-ink mb-3">{t('billing.invoices')}</div>
          <div className="space-y-2">
            {billing.invoices.map((inv) => (
              <div key={inv.id} className="flex items-center justify-between text-[12.5px]">
                <span className="text-ink-soft">
                  {inv.number || inv.id.slice(0, 8)} · {fmt.date(inv.created_at)}
                </span>
                <span className="flex items-center gap-3">
                  <span className="font-medium text-ink">
                    {fmt.currency(inv.amount_cents / 100, { currency: inv.currency })}
                  </span>
                  {inv.hosted_url && (
                    <a
                      href={inv.hosted_url}
                      target="_blank"
                      rel="noreferrer"
                      className="text-accent font-medium"
                    >
                      {t('billing.view')}
                    </a>
                  )}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}

      <TelemetryCard />
    </div>
  );
}

// Exported for the General tab: a self-hosted instance has no billing tab, and
// the telemetry consent must stay reachable there (#612).
export function TelemetryCard() {
  const { t } = useI18n();
  const { data } = useTelemetry();
  const setTelemetry = useSetTelemetry();
  if (!data) return null;
  return (
    <div className="or-card px-[22px] py-5 mt-4">
      <Switch
        checked={data.enabled}
        disabled={data.env_forced_off || setTelemetry.isPending}
        onChange={() => setTelemetry.mutate(!data.consent)}
        label={t('telemetry.title')}
        description={data.env_forced_off ? t('telemetry.forced') : t('telemetry.about')}
      />
      {data.schema_url && (
        <a
          href={data.schema_url}
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center min-h-6 mt-1 text-[12.5px] text-accent font-medium"
        >
          {t('telemetry.schema')}
        </a>
      )}
    </div>
  );
}
