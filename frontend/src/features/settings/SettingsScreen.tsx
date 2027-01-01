// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Settings (OpenRisk.dc.html §6.16) — the consolidation point for every admin
// feature. Internal nav + tabs: General, Members (real /users), RBAC, API Tokens
// (real /auth/pat), Organizations, Audit log, Custom Fields (real /custom-fields),
// Integrations, Notifications, Security, Billing, Danger. Endpoints whose tables
// aren't migrated yet (roles/tenants/audit) degrade to an honest unavailable state.

import { useState } from 'react';
import { useNavigate, useLocation } from 'react-router';
import { SlidersHorizontal, Shield, FileText, Check, Database } from 'lucide-react';
import {
  PageFrame,
  PageHeader,
  Btn,
  Card,
  SkeletonRows,
  EmptyState,
  ErrorState,
} from '../../shared/ui';
import { Button, Select } from '../../shared/ds';
import { useUIStrings } from '../../shared/uiStrings';
import { usePermissions } from '../../hooks/usePermissions';
import { AccessDenied } from '../../shared/AccessDenied';
import { useUIStore } from '../../store/uiStore';
import { useAuthStore } from '../../hooks/useAuthStore';
import { SessionsPanel } from '../auth/SessionsPanel';
import { ChangePasswordCard } from '../auth/ChangePasswordCard';
import { AccountEmailRow } from './AccountEmailRow';
import { MembersView } from '../organization/MembersView';
import { useCustomFields } from './adminData';
import { ApiTokensPanel } from './ApiTokensPanel';
import {
  useNotificationPreferences,
  useUpdateNotificationPreferences,
} from '../notifications/useNotifications';
import type { NotificationPreferencePatch } from '../notifications/notificationService';
import { useChannelConfig } from '../automation/useAutomation';
import { useVulnIntegrations, useVulnTicketing } from '../vulnerabilities/useVulnIntegrations';
import { PersonalizeCard } from '../onboarding/PersonalizeCard';
import { BillingPanel, TelemetryCard } from '../billing/BillingPanel';
import { useEntitlements, useIsSelfHosted } from '../billing/useEntitlements';
import { planDisplayName } from '../../components/layout/planNames';
import {
  SETTINGS_GROUPS,
  isTabKey,
  settingsTabFrom,
  settingsTabPath,
  settingsTabShown,
  settingsTabAdminOnly,
  settingsTabVisible,
  type TabKey,
} from './settingsTabs';
import { DangerZonePanel } from '../billing/DangerZonePanel';
import { useOrganization } from '../organization/useOrganization';
import { MFAPolicyPanel, MFAAccountPanel } from './MFAPolicyPanel';
import { NoticeEmailPolicyPanel } from './NoticeEmailPolicyPanel';
import { OrganizationProfileForm } from './OrganizationProfileForm';
import { OrganizationLogoField } from './OrganizationLogoField';
import { OrgLogo } from '../organization/OrgLogo';
import { ProfileTab } from '../profile/ProfileTab';
import { useI18n } from '../../hooks/useI18n';
import { localeTag } from '../../i18n/locales';

type Tr = (fr: string, en: string) => string;

/* ---- reusable bits ----
 *
 * The three components removed here (W0-05 / D12) were `Toggle` (flipped local
 * state and persisted nothing), `ToggleRow` (rendered it), and `Field` (an
 * `<input defaultValue>` with no onChange and no save, so anything typed was
 * discarded on unmount). All three were unreferenced by the time this wave ran,
 * but they are exactly the primitives a hurried change reaches for — a settings
 * screen that looks saved is the easiest lie in the product to write by
 * accident. Deleted rather than left as a template.
 *
 * `SavedToggleRow` (localStorage-backed) is replaced by `ServerToggleRow`, which
 * writes to an API and reports what the server answered.
 */

/**
 * A switch bound to server state.
 *
 * Three properties the localStorage version did not have:
 *
 *  - the position rendered is the SERVER's, not an optimistic guess;
 *  - "Saved ✓" appears when the API confirms, and an error appears when it does
 *    not, instead of a timer that always says success;
 *  - it is disabled while in flight, so a double-click cannot race two patches.
 */
function ServerToggleRow({
  label,
  sub,
  checked,
  onChange,
  busy,
  disabled,
  disabledReason,
  tr,
}: {
  label: string;
  sub?: string | null;
  checked: boolean;
  onChange: (next: boolean) => Promise<unknown>;
  busy?: boolean;
  disabled?: boolean;
  disabledReason?: string;
  tr: Tr;
}) {
  const [state, setState] = useState<'idle' | 'saved' | 'error'>('idle');
  const toggle = async () => {
    setState('idle');
    try {
      await onChange(!checked);
      setState('saved');
      window.setTimeout(() => setState((s) => (s === 'saved' ? 'idle' : s)), 1600);
    } catch {
      // Left visible: a preference that failed to save is exactly the thing the
      // user must not be told is fine.
      setState('error');
    }
  };
  const inert = !!disabled || !!busy;
  return (
    <div className="flex items-center justify-between gap-5 py-[15px] border-b border-border-subtle last:border-b-0 last:pb-0">
      <div className="flex-1">
        <div className="text-[13.5px] font-medium text-ink" style={{ opacity: disabled ? 0.6 : 1 }}>
          {label}
        </div>
        {sub && <div className="text-[12px] text-ink-soft mt-0.5 leading-snug">{sub}</div>}
        {disabled && disabledReason && (
          <div className="text-[12px] mt-0.5 leading-snug" style={{ color: 'var(--medium)' }}>
            {disabledReason}
          </div>
        )}
      </div>
      <div className="flex items-center gap-2.5 shrink-0">
        <span
          className="text-[11.5px] font-medium transition-opacity"
          role="status"
          style={{
            color: state === 'error' ? 'var(--critical)' : 'var(--low)',
            opacity: state === 'idle' ? 0 : 1,
          }}
        >
          {state === 'error'
            ? tr('Non enregistré. Réessayez.', 'Not saved. Try again.')
            : tr('Enregistré', 'Saved')}
        </span>
        <button
          onClick={toggle}
          disabled={inert}
          className="relative shrink-0 disabled:opacity-50"
          style={{
            width: 42,
            height: 24,
            borderRadius: 20,
            background: checked ? 'var(--accent)' : 'var(--bg-hover)',
            transition: 'background-color var(--motion-hover)',
          }}
          aria-pressed={checked}
          aria-label={label}
          data-testid={`pref-toggle-${label.replace(/\s+/g, '-').toLowerCase()}`}
        >
          <span
            className="absolute rounded-full bg-surface-1"
            style={{
              width: 20,
              height: 20,
              top: 2,
              left: 2,
              transform: checked ? 'translateX(18px)' : 'none',
              transition: 'transform var(--dur-base) var(--ease-out)',
              boxShadow: 'var(--elev-1)',
            }}
          />
        </button>
      </div>
    </div>
  );
}

/**
 * A statement of behaviour the product enforces and does not let you configure.
 *
 * Replaces two switches (W0-05 / D3) whose labels described real server-side
 * enforcement — evidence required before a control counts as implemented, scores
 * recalculated after every scan — for which no configuration column exists
 * anywhere in the backend. They were on by default, could be switched off, and
 * switching them off changed nothing: the server went on enforcing.
 *
 * A lock and a sentence is the honest rendering. Turning them into real settings
 * would mean letting an administrator disable an evidence requirement, which is
 * a policy decision this wave is not entitled to make.
 */
function EnforcedPolicyRow({ label, sub, tr }: { label: string; sub: string; tr: Tr }) {
  return (
    <div className="flex items-center justify-between gap-5 py-[15px] border-b border-border-subtle last:border-b-0 last:pb-0">
      <div className="flex-1">
        <div className="text-[13.5px] font-medium text-ink">{label}</div>
        <div className="text-[12px] text-ink-soft mt-0.5 leading-snug">{sub}</div>
      </div>
      <span
        className="shrink-0 inline-flex items-center gap-1.5 text-[11px] font-medium px-2 py-1 rounded-full"
        style={{ color: 'var(--low)', background: 'color-mix(in srgb,var(--low) 14%,transparent)' }}
      >
        <Shield size={12} /> {tr('Toujours actif', 'Always on')}
      </span>
    </div>
  );
}

const Title = ({ children }: { children: React.ReactNode }) => (
  <div className="text-[14px] font-medium text-ink mb-3.5">{children}</div>
);

/** Honest state for endpoints whose backing tables aren't provisioned yet. */
function Unavailable({ tr }: { tr: Tr }) {
  return (
    <Card>
      <EmptyState
        icon={Database}
        title={tr('Bientôt disponible', 'Not available yet')}
        description={tr(
          'Ce module n’est pas disponible ici : la base de données doit d’abord être mise à jour (migration).',
          'This module is not available here yet: the database needs a migration first.',
        )}
      />
    </Card>
  );
}

/** Settings use the width of every other page. Two columns of cards rather than one
 *  stretched card: a switch stays near the words it belongs to. */
const TWO_COLUMNS = 'grid gap-4 items-start xl:grid-cols-2 [&>*]:!mb-0';

export function SettingsScreen() {
  const { t } = useI18n();
  const L = useUIStrings();
  const lang = useUIStore((s) => s.lang);
  const tr: Tr = (fr, en) => (lang === 'fr' ? fr : en);
  // The address is the only state: the menu lives in the sidebar (SettingsNav).
  const navigate = useNavigate();
  const { pathname, search } = useLocation();
  const selfHosted = useIsSelfHosted();
  const admin = usePermissions().isAdmin();
  const shownTab = settingsTabShown(settingsTabFrom(pathname, search), selfHosted, 'general');

  const groups = SETTINGS_GROUPS.map((g) => ({
    key: g.key,
    tabs: (g.tabs as readonly TabKey[]).filter(
      (k) => settingsTabVisible(k, selfHosted) && (admin || !settingsTabAdminOnly(k)),
    ),
  })).filter((g) => g.tabs.length > 0);

  if (settingsTabAdminOnly(shownTab) && !admin) {
    return <AccessDenied permission="" adminOnly pathname={pathname} />;
  }

  return (
    <PageFrame>
      <div>
        {/* Below lg the menu is inside the closed drawer, so the page offers it too. */}
        <Select
          className="lg:hidden mb-5"
          aria-label={t('settings.menu')}
          value={shownTab}
          onChange={(e) => isTabKey(e.target.value) && navigate(settingsTabPath(e.target.value))}
        >
          {groups.map((g) => (
            <optgroup key={g.key} label={t(`settings.group.${g.key}`)}>
              {g.tabs.map((k) => (
                <option key={k} value={k}>
                  {t(`settings.tab.${k}.label`)}
                </option>
              ))}
            </optgroup>
          ))}
        </Select>
        <PageHeader
          eyebrow={L.setTitle}
          title={t(`settings.tab.${shownTab}.label`)}
          subtitle={t(`settings.tab.${shownTab}.about`)}
        />
        {shownTab === 'profile' && (
          <>
            <ProfileTab
              tr={tr}
              beside={
                <Card style={{ padding: '20px 22px' }}>
                  <PersonalizeCard />
                </Card>
              }
            />
          </>
        )}
        {shownTab === 'general' && <GeneralTab tr={tr} />}
        {shownTab === 'general' && selfHosted && (
          <div className="mt-6">
            <TelemetryCard />
          </div>
        )}
        {shownTab === 'members' && <MembersView />}
        {shownTab === 'tokens' && <ApiTokensPanel tr={tr} lang={lang} />}
        {shownTab === 'fields' && <CustomFieldsTab tr={tr} />}
        {shownTab === 'integrations' && <IntegrationsTab tr={tr} />}
        {shownTab === 'notif' && <NotifTab tr={tr} />}
        {shownTab === 'security' && <SecurityTab />}
        {shownTab === 'billing' && <BillingPanel />}
        {shownTab === 'policies' && <PoliciesTab tr={tr} />}
        {shownTab === 'danger' && <DangerZonePanel />}
      </div>
    </PageFrame>
  );
}

/* ==================== real tabs ==================== */

function CustomFieldsTab({ tr }: { tr: Tr }) {
  const { fields, isLoading, isError } = useCustomFields();
  if (isError) return <Unavailable tr={tr} />;
  return (
    <Card style={{ padding: '8px 8px 0', overflow: 'hidden' }}>
      {isLoading ? (
        <SkeletonRows rows={3} />
      ) : fields.length === 0 ? (
        // The primary action here used to be a button whose entire effect was
        // `toast('Field editor — coming soon')`. An empty state whose CTA does
        // nothing is worse than one with no CTA: it reads as "you have not done
        // this yet" when the truth is "you cannot do this here". No editor
        // exists, so the state says so and offers the two things that do work —
        // the documented API, and a way back to a screen that functions
        // (W0-05 / D4).
        <EmptyState
          icon={SlidersHorizontal}
          title={tr('Éditeur de champs indisponible', 'Field editor unavailable')}
          description={tr(
            'Les champs personnalisés se créent aujourd’hui via l’API (POST /custom-fields) ; l’éditeur n’est pas encore disponible dans cet écran. Ceux qui existent déjà sont listés ici.',
            'Custom fields are created through the API today (POST /custom-fields); the in-app editor is not available yet. Any that already exist are listed here.',
          )}
          primaryAction={
            <Btn
              label={tr('Voir la documentation API', 'View the API docs')}
              icon={FileText}
              onClick={() => window.open('/docs/API_REFERENCE.md', '_blank', 'noopener')}
            />
          }
        />
      ) : (
        <div className="p-3 flex flex-col gap-2">
          {fields.map((f) => (
            <div
              key={f.id}
              className="flex items-center gap-3 px-3 py-2.5 rounded-[10px]"
              style={{ border: '1px solid var(--border)' }}
            >
              <SlidersHorizontal size={16} className="text-ink-muted" />
              <div className="flex-1">
                <div className="text-[13.5px] font-medium text-ink">{f.label || f.name}</div>
                <div className="text-[11.5px] text-ink-muted">
                  {f.field_type} · {f.entity_type}
                </div>
              </div>
              {f.required && (
                <span className="text-[11px] font-medium" style={{ color: 'var(--high)' }}>
                  {tr('requis', 'required')}
                </span>
              )}
            </div>
          ))}
        </div>
      )}
    </Card>
  );
}

/* ==================== static tabs ==================== */

function GeneralTab({ tr }: { tr: Tr }) {
  const lang = useUIStore((s) => s.lang);
  const { data: org, isLoading, isError, refetch } = useOrganization();
  // The plan the tenant actually gets (#612): on a self-hosted instance the
  // stored column says "free" while every organisation is Self-hosted.
  const { data: ent } = useEntitlements();

  if (isLoading) {
    return (
      <Card style={{ padding: '20px 22px' }}>
        <SkeletonRows rows={4} />
      </Card>
    );
  }
  if (isError || !org) {
    return (
      <Card style={{ padding: '20px 22px' }}>
        <ErrorState
          title={tr("Impossible de charger l'organisation", 'Could not load the organization')}
          description={tr(
            'Si le problème persiste, contactez un administrateur.',
            'If it keeps happening, contact an administrator.',
          )}
          retryLabel={tr('Réessayer', 'Retry')}
          onRetry={() => void refetch()}
        />
      </Card>
    );
  }

  const created = new Date(org.created_at).toLocaleDateString(localeTag(lang), {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });

  return (
    <>
      <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
        <div className="flex items-center gap-4 mb-5">
          <OrgLogo name={org.name || 'OR'} hasLogo={org.has_logo} size={56} radius={14} />
          <div className="min-w-0">
            <div className="text-[16px] font-medium text-ink truncate">{org.name}</div>
            <div className="mono text-[12px] text-ink-muted">{org.slug}</div>
          </div>
        </div>
        {/* Plan, status, creation date and owner are not the administrator's
            to edit here; the profile and regional settings are, when the
            server says so (#299). */}
        <dl
          className="grid gap-x-6 gap-y-[14px] mb-5"
          style={{ gridTemplateColumns: 'repeat(auto-fit,minmax(200px,1fr))' }}
        >
          <ReadOnly
            label={tr('Plan', 'Plan')}
            value={(ent && planDisplayName(ent.plan)) ?? org.plan}
          />
          <ReadOnly
            label={tr('Statut', 'Status')}
            value={org.is_active ? tr('Active', 'Active') : tr('Suspendue', 'Suspended')}
          />
          <ReadOnly label={tr('Créée le', 'Created')} value={created} />
          <ReadOnly label={tr('Propriétaire', 'Owner')} value={org.owner_name || '—'} />
          {!org.can_edit && (
            <>
              {org.industry && <ReadOnly label={tr('Secteur', 'Industry')} value={org.industry} />}
              {org.website && <ReadOnly label={tr('Site web', 'Website')} value={org.website} />}
              <ReadOnly
                label={tr('Fuseau horaire', 'Time zone')}
                value={org.timezone || tr('non défini', 'not set')}
                muted={!org.timezone}
              />
              {org.default_locale && (
                <ReadOnly
                  label={tr('Langue par défaut', 'Default language')}
                  value={org.default_locale}
                />
              )}
              {org.date_format && (
                <ReadOnly label={tr('Format de date', 'Date format')} value={org.date_format} />
              )}
            </>
          )}
        </dl>
        {!org.can_edit && org.description && (
          <p className="text-[12.5px] text-ink-soft leading-relaxed mb-2">{org.description}</p>
        )}
        {org.can_edit && <OrganizationLogoField org={org} tr={tr} />}
      </Card>
      {org.can_edit && <OrganizationProfileForm org={org} tr={tr} />}
    </>
  );
}

function ReadOnly({ label, value, muted }: { label: string; value: string; muted?: boolean }) {
  return (
    <div>
      <dt className="text-[11.5px] font-medium text-ink-muted mb-1">{label}</dt>
      <dd className="text-[13.5px] text-ink" style={{ opacity: muted ? 0.6 : 1 }}>
        {value}
      </dd>
    </div>
  );
}

/**
 * Integrations (W0-05 / D1).
 *
 * This tab rendered six providers from a literal, with Slack, Microsoft Teams
 * and Splunk shown as ENABLED — on every tenant, in every deployment, from the
 * day it shipped. The switches flipped local state and persisted nothing, so a
 * reload restored the same three "connected" channels.
 *
 * That is the most expensive shape of deceptive UI a security product can have.
 * A user who sees Slack connected stops watching Slack for alerts that are not
 * going there. It is not a cosmetic defect; it is a monitoring gap the interface
 * created and then concealed.
 *
 * There was no need to invent any of it. OpenRisk has three real, tenant-scoped
 * integration surfaces, each with its own configuration screen:
 *
 *   - /automation/channels        — Slack, Teams, outbound webhook, SMS, e-mail
 *   - /vulnerabilities/integrations — scanner sources (Nessus, Qualys, Defender…)
 *   - /vulnerabilities/ticketing  — Jira / ServiceNow
 *
 * This tab now reads all three and reports what is actually configured. It shows
 * a count only when one was measured, and every card routes to the screen that
 * owns the configuration rather than pretending to own it here. No secret is
 * read back: the channel API exposes `has_slack`-style booleans precisely so a
 * UI can say "configured" without ever handling a webhook URL.
 */
function IntegrationsTab({ tr }: { tr: Tr }) {
  const { t } = useI18n();
  const navigate = useNavigate();
  const channels = useChannelConfig();
  const scanners = useVulnIntegrations();
  const ticketing = useVulnTicketing();

  const loading = channels.isLoading || scanners.isLoading || ticketing.isLoading;
  // Each source degrades on its own. One failing endpoint must not blank the
  // other two — and must not be rendered as "nothing connected", which would be
  // the same lie pointing the other way.
  const ch = channels.data;
  const scanList = scanners.data ?? [];
  const tick = ticketing.data;

  type Row = {
    key: string;
    name: string;
    desc: string;
    configured: boolean;
    enabled: boolean;
    unknown: boolean;
    where: string;
  };

  const chRow = (
    key: string,
    name: string,
    desc: string,
    configured: boolean | undefined,
    enabled: boolean | undefined,
  ): Row => ({
    key,
    name,
    desc,
    configured: !!configured,
    enabled: !!enabled,
    unknown: channels.isError || !ch,
    where: '/automation?tab=channels',
  });

  const rows: Row[] = [
    chRow(
      'slack',
      'Slack',
      tr('Alertes d’automatisation et d’incident', 'Automation and incident alerts'),
      ch?.has_slack,
      ch?.slack_enabled,
    ),
    chRow(
      'teams',
      'Microsoft Teams',
      tr('Alertes d’automatisation et d’incident', 'Automation and incident alerts'),
      ch?.has_teams,
      ch?.teams_enabled,
    ),
    chRow(
      'webhook',
      tr('Webhook sortant', 'Outbound webhook'),
      tr('Envoi signé (HMAC-SHA256)', 'Signed payload (HMAC-SHA256)'),
      ch?.has_webhook,
      ch?.webhook_enabled,
    ),
    chRow(
      'sms',
      'SMS',
      tr('Passerelle HTTP générique', 'Generic HTTP gateway'),
      ch?.has_sms,
      ch?.sms_enabled,
    ),
    {
      key: 'ticketing',
      name: tick?.provider === 'servicenow' ? 'ServiceNow' : 'Jira',
      desc: tr('Ouvrir un ticket depuis une vulnérabilité', 'Open a ticket from a vulnerability'),
      configured: !!tick?.has_credentials,
      enabled: !!tick?.enabled,
      unknown: ticketing.isError,
      where: '/vulnerabilities',
    },
  ];

  const scannersConfigured = scanList.filter((s) => s.has_credentials || s.webhook_enabled).length;

  return (
    <>
      {loading ? (
        <Card style={{ padding: '20px 22px' }}>
          <SkeletonRows rows={4} />
        </Card>
      ) : (
        <Card className="overflow-hidden">
          <ul className="list-none m-0 p-0 divide-y divide-border-subtle">
            {rows.map((r) => (
              <IntegrationRow
                key={r.key}
                name={r.name}
                desc={r.desc}
                state={<IntegrationState row={r} tr={tr} />}
                action={r.configured ? tr('Gérer', 'Manage') : tr('Configurer', 'Configure')}
                onOpen={() => navigate(r.where)}
              />
            ))}
            {/* Scanner sources are a list, not a fixed set, so this row reports a
                measured count and routes to the register that owns them. */}
            <IntegrationRow
              name={tr('Sources de vulnérabilités', 'Vulnerability sources')}
              desc={
                scanners.isError
                  ? tr('État indisponible.', 'State unavailable.')
                  : scannersConfigured > 0
                    ? `${t('common.sources', { count: scannersConfigured })} (Nessus, Qualys, Defender…).`
                    : tr(
                        'Aucune source connectée. Connectez un scanner pour importer des vulnérabilités.',
                        'No source connected. Connect a scanner to start importing vulnerabilities.',
                      )
              }
              action={
                scannersConfigured > 0
                  ? tr('Gérer', 'Manage')
                  : tr('Connecter une source', 'Connect a source')
              }
              onOpen={() => navigate('/vulnerabilities')}
            />
          </ul>
        </Card>
      )}
    </>
  );
}

function IntegrationRow({
  name,
  desc,
  state,
  action,
  onOpen,
}: {
  name: string;
  desc: string;
  state?: React.ReactNode;
  action: string;
  onOpen: () => void;
}) {
  const { t } = useI18n();
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 px-5 py-3.5">
      <div className="flex-1 min-w-[180px]">
        <div className="text-[13.5px] font-medium text-ink">{name}</div>
        <div className="text-[12.5px] text-ink-soft">{desc}</div>
      </div>
      {state}
      <Button
        variant="soft"
        size="sm"
        onClick={onOpen}
        aria-label={`${action}${t('common.colon')} ${name}`}
      >
        {action}
      </Button>
    </li>
  );
}

/**
 * The connection state of one integration.
 *
 * Three states, and the third is the one that matters: "unknown" is rendered
 * when the endpoint that would answer failed. Falling back to "not connected"
 * would be a guess dressed as a fact — and in this tab, a wrong guess in either
 * direction is the bug being fixed.
 */
function IntegrationState({
  row,
  tr,
}: {
  row: { configured: boolean; enabled: boolean; unknown: boolean };
  tr: Tr;
}) {
  if (row.unknown) {
    return (
      <span
        className="text-[11px] font-medium px-2 py-1 rounded-full"
        style={{
          color: 'var(--medium)',
          background: 'color-mix(in srgb,var(--medium) 14%,transparent)',
        }}
      >
        {tr('État inconnu', 'State unknown')}
      </span>
    );
  }
  if (!row.configured) {
    return (
      <span
        className="text-[11px] font-medium px-2 py-1 rounded-full"
        style={{ color: 'var(--fg-muted)', background: 'var(--bg-hover)' }}
      >
        {tr('Non connecté', 'Not connected')}
      </span>
    );
  }
  // Configured but switched off is a real and useful distinction: the
  // credentials are there, the channel is deliberately silent.
  if (!row.enabled) {
    return (
      <span
        className="text-[11px] font-medium px-2 py-1 rounded-full"
        style={{
          color: 'var(--medium)',
          background: 'color-mix(in srgb,var(--medium) 14%,transparent)',
        }}
      >
        {tr('Configuré · en pause', 'Configured · paused')}
      </span>
    );
  }
  return (
    <span
      className="text-[11px] font-medium px-2 py-1 rounded-full inline-flex items-center gap-1"
      style={{ color: 'var(--low)', background: 'color-mix(in srgb,var(--low) 14%,transparent)' }}
    >
      <Check size={11} /> {tr('Actif', 'Active')}
    </span>
  );
}

/**
 * Notification preferences (W0-05 / D2).
 *
 * Every switch on this screen used to write to localStorage. Three consequences:
 * nothing changed what was delivered; the settings followed the BROWSER rather
 * than the person, so they carried to the next user to sign in; and two of the
 * five "notify me when" rows described events the product does not emit at all
 * (a score rising by 10%, a weekly digest).
 *
 * It now reads and writes GET/PATCH /notifications/preferences — per user, per
 * tenant — and the backend consults that row before it sends
 * (domain.NotificationPreference.Allows). Only switches the server honours are
 * offered; the rows for events that do not exist are gone rather than restyled.
 */
function NotifTab({ tr }: { tr: Tr }) {
  const user = useAuthStore((s) => s.user);
  const { prefs, isLoading, isError, refetch } = useNotificationPreferences();
  const update = useUpdateNotificationPreferences();

  // No default object while loading: rendering a switch position the server has
  // not confirmed is the same lie in a smaller frame.
  if (isLoading)
    return (
      <Card style={{ padding: '20px 22px' }}>
        <SkeletonRows rows={5} />
      </Card>
    );
  if (isError || !prefs) {
    return (
      <Card style={{ padding: '20px 22px' }}>
        <ErrorState
          title={tr('Préférences indisponibles', 'Preferences unavailable')}
          description={tr(
            'Impossible de lire vos préférences de notification. Si le problème persiste, contactez un administrateur.',
            'Could not read your notification preferences. If it keeps happening, contact an administrator.',
          )}
          retryLabel={tr('Réessayer', 'Retry')}
          onRetry={() => void refetch()}
        />
      </Card>
    );
  }

  const set = (patch: NotificationPreferencePatch) => update.mutateAsync(patch);
  const muted = prefs.disable_all_notifications;

  return (
    <div className={TWO_COLUMNS}>
      <div className="grid gap-4 [&>*]:!mb-0">
        <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
          <Title>{tr('Tout couper', 'Mute everything')}</Title>
          <ServerToggleRow
            tr={tr}
            label={tr('Suspendre toutes les notifications', 'Pause all notifications')}
            sub={tr(
              'Coupe la cloche et les e-mails, quels que soient les réglages ci-dessous.',
              'Silences the bell and email, whatever the switches below say.',
            )}
            checked={muted}
            busy={update.isPending}
            onChange={(next) => set({ disable_all_notifications: next })}
          />
        </Card>

        <Card style={{ padding: '20px 22px' }}>
          <Title>{tr('Dans l’application', 'In-app')}</Title>
          {/* The stored row has per-event columns for e-mail, Slack and webhook,
            but only a global switch for in-app. Offering per-event in-app rows
            would mean showing switches the server cannot honour, so this says
            what it actually controls. */}
          <div className="text-[12.5px] text-ink-soft leading-relaxed">
            {muted
              ? tr(
                  'La cloche est suspendue. Réactivez les notifications ci-dessus pour la recevoir à nouveau.',
                  'The bell is paused. Turn notifications back on above to start receiving it again.',
                )
              : tr(
                  'La cloche reçoit tous les événements de votre organisation qui vous concernent. Le filtrage par type d’événement n’est disponible que pour l’e-mail pour le moment.',
                  'The bell receives every event in your organisation that concerns you. Filtering by event type is available for email only for now.',
                )}
          </div>
          <div className="mt-3.5">
            <ServerToggleRow
              tr={tr}
              label={tr('Sons de notification', 'Notification sounds')}
              checked={prefs.enable_sound_notifications}
              busy={update.isPending}
              disabled={muted}
              disabledReason={tr(
                'Toutes les notifications sont suspendues.',
                'All notifications are paused.',
              )}
              onChange={(next) => set({ enable_sound_notifications: next })}
            />
            <ServerToggleRow
              tr={tr}
              label={tr('Notifications du navigateur', 'Desktop notifications')}
              checked={prefs.enable_desktop_notifications}
              busy={update.isPending}
              disabled={muted}
              disabledReason={tr(
                'Toutes les notifications sont suspendues.',
                'All notifications are paused.',
              )}
              onChange={(next) => set({ enable_desktop_notifications: next })}
            />
          </div>
        </Card>
      </div>
      <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
        <Title>{tr('E-mail', 'Email')}</Title>
        <div className="text-[12.5px] text-ink-soft mb-1">
          {user?.email || tr('Adresse du compte', 'Account address')}
        </div>
        {(
          [
            [
              'email_on_critical_risk',
              tr('Un risque critique est signalé', 'A critical risk is raised'),
              tr('Inclut les escalades de SLA.', 'Includes SLA escalations.'),
            ],
            [
              'email_on_mitigation_deadline',
              tr('L’échéance d’un plan de traitement approche', 'A mitigation deadline approaches'),
              tr(
                'Rappels 7 jours avant, la veille, puis une fois l’échéance dépassée.',
                'Reminders 7 days before, 1 day before and once the deadline has passed.',
              ),
            ],
            [
              'email_on_action_assigned',
              tr('Une action m’est assignée', 'An action is assigned to me'),
              null,
            ],
            [
              'email_on_risk_update',
              tr('Un risque que je suis est modifié', 'A risk I follow is updated'),
              tr(
                'Ne concerne pas les risques dont vous êtes responsable : leurs changements d’état vous sont toujours envoyés, sauf la résolution (réglage ci-dessous) et la pause globale.',
                'This does not cover risks you own: their state changes are always sent to you, except resolution (setting below) and the global pause.',
              ),
            ],
            ['email_on_risk_resolved', tr('Un risque est résolu', 'A risk is resolved'), null],
          ] as const
        ).map(([key, label, sub]) => (
          <ServerToggleRow
            key={key}
            tr={tr}
            label={label}
            sub={sub}
            checked={prefs[key]}
            busy={update.isPending}
            disabled={muted}
            disabledReason={tr(
              'Toutes les notifications sont suspendues.',
              'All notifications are paused.',
            )}
            onChange={(next) => set({ [key]: next })}
          />
        ))}
      </Card>
    </div>
  );
}

function SecurityTab() {
  const { t } = useI18n();
  return (
    <div className={TWO_COLUMNS}>
      <div className="grid gap-4 [&>*]:!mb-0">
        <MFAAccountPanel />
        {/* #720 — change the password without leaving the session. */}
        <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
          <ChangePasswordCard />
        </Card>
        {/* #1916 — the account address is a credential: changing it lives with the password. */}
        <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
          <AccountEmailRow fallback={t('accountEmail.section')} />
        </Card>
      </div>
      {/* Real device list, backed by GET/DELETE /auth/sessions. This card used to
          show only the current device and a "multi-device history will arrive"
          note; the sessions API now exists, so it lists every signed-in device
          and can revoke them. */}
      <Card style={{ padding: '20px 22px' }}>
        <SessionsPanel />
      </Card>
    </div>
  );
}

/** What the organisation imposes on everybody: the settings an administrator
 *  chooses, then the rules the server applies to every organisation. */
function PoliciesTab({ tr }: { tr: Tr }) {
  return (
    <div className={TWO_COLUMNS}>
      {/* OR26-03 — the grace window an administrator sets for privileged accounts. */}
      <MFAPolicyPanel />
      {/* #997 — the organization's grouping window for notice e-mails. */}
      <NoticeEmailPolicyPanel tr={tr} />
      {/* These were switches until W0-05. Both described enforcement the server
          really does, neither had a configuration column behind it, and turning
          one off changed nothing — the guard went on refusing. Stated as policy
          instead of offered as a choice the product cannot honour. */}
      <Card className="xl:col-span-2" style={{ padding: '20px 22px' }}>
        <Title>{tr('Règles appliquées', 'Enforced policy')}</Title>
        <div className="text-[12.5px] text-ink-soft mb-1 leading-relaxed">
          {tr(
            'Ces règles sont appliquées par le serveur pour toutes les organisations et ne sont pas configurables.',
            'These rules are enforced by the server for every organisation and are not configurable.',
          )}
        </div>
        <EnforcedPolicyRow
          tr={tr}
          label={tr('Preuve obligatoire', 'Evidence required')}
          sub={tr(
            'Un contrôle ne peut pas passer à « Implémenté » sans au moins une preuve attachée.',
            'A control cannot be marked "Implemented" without at least one piece of evidence attached.',
          )}
        />
        <EnforcedPolicyRow
          tr={tr}
          label={tr('Recalcul automatique des scores', 'Automatic score recalculation')}
          sub={tr(
            'Les scores sont recalculés à chaque changement de criticité d’actif et après chaque scan.',
            'Scores are recalculated every time the criticality of an asset changes and after every scan.',
          )}
        />
        <EnforcedPolicyRow
          tr={tr}
          label={tr('Règles du cycle de vie', 'Lifecycle rules')}
          sub={tr(
            'Un risque ne peut être « Traité » que si chaque plan de traitement est terminé ou annulé avec un motif, ni « Risque résiduel accepté » sans approbation. Un risque non traité se clôture avec un motif et l’accord de son responsable et du RSSI.',
            'A risk can only reach "Mitigated" once every mitigation is finished or cancelled with a reason, and "Residual accepted" only with an approval. An untreated risk closes with a reason and the agreement of its owner and the CISO.',
          )}
        />
      </Card>
    </div>
  );
}
