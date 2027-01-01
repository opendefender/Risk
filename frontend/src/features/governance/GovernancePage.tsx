// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Governance (spec §15). Four views:
//  - Audit trail: an interactive, filterable journal with before→after diffs + CSV export.
//  - Approvals: the Maker-Checker inbox — submit a request, approve/reject a step.
//  - Delegations: time-boxed grants of one user's rights to another.
//  - Workflows: the admin config of approval chains (trigger = entity_type + action).

import { People } from '../../shared/people/People';
import { RiskChoice } from '../mitigations/RiskChoice';
import { controlClasses } from '../../shared/ds/fieldContext';
import { useConfirm } from '../../shared/useConfirm';
import { focusFirstInvalid } from '../../shared/focusFirstInvalid';
import { useId, useMemo, useRef, useState } from 'react';
import { Link, useLocation, useSearchParams } from 'react-router';
import { toast } from 'sonner';
import { Button, Modal, Drawer } from '../../shared/ds';
import {
  Scale,
  Download,
  ChevronRight,
  ChevronDown,
  Plus,
  Trash2,
  Check,
  X,
  UserPlus,
  ShieldCheck,
  Clock,
  ArrowRight,
  FileClock,
} from 'lucide-react';
import { PageFrame, PageHeader, Btn, Card, SkeletonRows, EmptyState, Chip } from '../../shared/ui';
import { Collapse, TabPanel, Tabs } from '../../shared/ds';
import {
  DataTable,
  useTableState,
  type Column,
  type Facet,
  type RowAction,
} from '../../shared/datatable';
import { useUIStore } from '../../store/uiStore';
import { useAuthStore } from '../../hooks/useAuthStore';
import { AccessDenied } from '../../shared/AccessDenied';
import {
  useAuditEvents,
  useDelegations,
  useApprovals,
  useApprovalDetail,
  useRequestTypes,
  useWorkflows,
  useGovernanceMutations,
} from './useGovernance';
import { AuditIntegrityPanel } from './AuditIntegrityPanel';
import { governanceService } from './governanceService';
import { approvalSchema, delegationSchema, missingFields, workflowSchema } from './requiredFields';
import { AcceptanceTerms } from '../risks/AcceptRisk';
import { PlanCapNotice } from '../billing/PlanCapNotice';
import { planCapErrorMessage } from '../billing/useEntitlements';
import type {
  AuditEvent,
  AuditAction,
  Delegation,
  ApprovalRequest,
  ApprovalWorkflow,
  WorkflowStep,
} from './governanceService';
import { useI18n } from '../../hooks/useI18n';
import { usePermissions } from '../../hooks/usePermissions';
import { UserPicker } from '../../shared/UserPicker';
import { permissionLabel } from '../rbac/access';
import { useRbacCatalog } from '../rbac/useRbac';

type Tab = 'audit' | 'approvals' | 'delegations' | 'workflows';

// Facet vocabularies for the audit trail. They mirror the values the API filters
// on; a value listed here that the API does not know would simply return zero
// rows, which is why they are kept next to the query rather than inlined in JSX.
const AUDIT_ACTIONS: AuditAction[] = [
  'create',
  'update',
  'delete',
  'submit',
  'approve',
  'reject',
  'delegate',
  'revoke',
  'export',
  'transfer',
];
const AUDIT_ENTITIES = [
  'asset',
  'compliance_control',
  'delegation',
  'approval_request',
  'audit_events',
];

const ACTION_COLOR: Record<AuditAction, string> = {
  create: 'var(--success)',
  update: 'var(--accent)',
  delete: 'var(--danger)',
  submit: 'var(--accent)',
  approve: 'var(--success)',
  reject: 'var(--danger)',
  delegate: 'var(--warning)',
  revoke: 'var(--danger)',
  login: 'var(--fg-secondary)',
  export: 'var(--fg-secondary)',
  transfer: 'var(--warning)',
};

const ACTION_LABEL: Record<AuditAction, [string, string]> = {
  create: ['Création', 'Created'],
  update: ['Modification', 'Updated'],
  delete: ['Suppression', 'Deleted'],
  submit: ['Soumission', 'Submitted'],
  approve: ['Approbation', 'Approved'],
  reject: ['Refus', 'Rejected'],
  delegate: ['Délégation', 'Delegated'],
  revoke: ['Révocation', 'Revoked'],
  login: ['Connexion', 'Signed in'],
  export: ['Export', 'Exported'],
  transfer: ['Transfert', 'Transferred'],
};

const ENTITY_LABEL: Record<string, [string, string]> = {
  asset: ['Actif', 'Asset'],
  risk: ['Risque', 'Risk'],
  risk_acceptance: ['Acceptation de risque', 'Risk acceptance'],
  compliance_control: ['Contrôle', 'Control'],
  delegation: ['Délégation', 'Delegation'],
  approval_request: ['Demande d’approbation', 'Approval request'],
  audit_events: ['Piste d’audit', 'Audit trail'],
  evidence: ['Preuve', 'Evidence'],
  vendor: ['Fournisseur', 'Vendor'],
  incident: ['Incident', 'Incident'],
  user: ['Utilisateur', 'User'],
  role: ['Rôle', 'Role'],
  setup: ['Installation', 'Setup'],
  organization_member: ['Membre', 'Member'],
  pat: ['Jeton API', 'API token'],
  preview: ['Aperçu', 'Preview'],
  report_job: ['Rapport', 'Report'],
  scanner_config: ['Configuration de scan', 'Scan configuration'],
};
/** A code with no label is at least spaced out. */
const entityLabel = (code: string, lang: string) =>
  ENTITY_LABEL[code]?.[lang === 'fr' ? 0 : 1] ?? code.replace(/_/g, ' ');
const actionLabel = (a: AuditAction, lang: string) => ACTION_LABEL[a]?.[lang === 'fr' ? 0 : 1] ?? a;
/** The recorded sentence, or one made from its two labels. */
const eventTitle = (e: AuditEvent, lang: string) =>
  e.summary && !e.summary.startsWith(`${e.action} ${e.entity_type}`)
    ? e.summary
    : `${actionLabel(e.action, lang)} · ${entityLabel(e.entity_type, lang)}`;

const STATUS_COLOR: Record<string, string> = {
  pending: 'var(--warning)',
  approved: 'var(--success)',
  rejected: 'var(--danger)',
  cancelled: 'var(--fg-secondary)',
  active: 'var(--success)',
  revoked: 'var(--danger)',
  expired: 'var(--fg-secondary)',
};

function fmt(ts?: string | null): string {
  if (!ts) return '—';
  const d = new Date(ts);
  return isNaN(d.getTime()) ? '—' : d.toLocaleString();
}

export function GovernancePage() {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const isAdmin = useAuthStore((s) => s.hasPermission)('*');

  // /governance/audit-trail must open the AUDIT TRAIL.
  //
  // It did not: the route rendered this component, which always started on
  // Approvals, so the URL — and the two legacy redirects that target it,
  // /audit-logs and /settings/audit-log — silently landed somewhere else. A
  // link that names one screen and opens another is a dead end that does not
  // look like one: the page renders fine, it is simply not the page asked for
  // (W0-05 / D13).
  const { pathname } = useLocation();
  const [params, setParams] = useSearchParams();
  const requestedAudit = pathname.endsWith('/audit-trail') || params.get('tab') === 'audit';
  const [tab, setTab] = useState<Tab>(() => {
    if (requestedAudit) return 'audit';
    const p = params.get('tab');
    return p === 'delegations' || p === 'workflows' ? p : 'approvals';
  });

  const { data: approvals = [] } = useApprovals({ status: 'pending' });

  const selectTab = (id: Tab) => {
    setTab(id);
    // Keep the URL honest about which screen is showing, so a reload or a copied
    // link reopens the same one.
    const next = new URLSearchParams(params);
    if (id === 'approvals') next.delete('tab');
    else next.set('tab', id);
    setParams(next, { replace: true });
  };

  return (
    <PageFrame>
      <PageHeader title={tr('Gouvernance', 'Governance')} />

      <Tabs<Tab>
        id="governance"
        label={tr('Sections de la gouvernance', 'Governance sections')}
        className="mb-4"
        value={tab}
        onChange={selectTab}
        items={[
          {
            id: 'approvals',
            label: tr('Approbations', 'Approvals'),
            count: approvals.length > 0 ? approvals.length : undefined,
          },
          { id: 'delegations', label: tr('Délégations', 'Delegations') },
          ...(isAdmin ? [{ id: 'workflows' as const, label: tr('Workflows', 'Workflows') }] : []),
          /* Shown to a non-admin only when they asked for it by URL — so the tab
             they landed on is visibly the one they selected, rather than the page
             quietly choosing another. */
          ...(isAdmin || tab === 'audit'
            ? [{ id: 'audit' as const, label: tr('Piste d’audit', 'Audit trail') }]
            : []),
        ]}
      />

      <TabPanel tabsId="governance" id={tab} active>
        {tab === 'approvals' && <ApprovalsView />}
        {tab === 'delegations' && <DelegationsView />}
        {tab === 'workflows' && isAdmin && <WorkflowsView />}
        {tab === 'audit' && isAdmin && <AuditView isAdmin={isAdmin} />}
        {/* The audit trail is admin-only server-side (/governance/audit-events
          answers 403). Rendering nothing left a non-admin who followed the URL
          looking at the Approvals empty state — "nothing to approve" — which
          reads as "there is no data" when the truth is "you may not see it".
          Those two call for different actions from whoever is reading, so they
          must not look the same (W0-05 / D14). */}
        {tab === 'audit' && !isAdmin && (
          <AccessDenied adminOnly permission="governance:audit:read" pathname={pathname} />
        )}
      </TabPanel>
    </PageFrame>
  );
}

// ---------------------------------------------------------------------------
// Audit trail — interactive journal with before→after diff + CSV export.
// ---------------------------------------------------------------------------
// The audit trail is the one table where "what changed" matters as much as
// "what happened", so the Before → After diff moved from an inline expander into
// a drawer: <DataTable> owns the row, the drawer owns the detail. Server-side
// paging (limit/offset), facets and search all round-trip to the API.
function AuditView({ isAdmin }: { isAdmin: boolean }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const [detail, setDetail] = useState<AuditEvent | null>(null);
  const [exporting, setExporting] = useState(false);

  const table = useTableState({ defaultPageSize: 50 });
  const { state } = table;

  const filter = useMemo(
    () => ({
      search: state.q.trim() || undefined,
      entity_type: state.filters.entity_type?.[0],
      action: state.filters.action?.[0],
      limit: state.pageSize,
      offset: (state.page - 1) * state.pageSize,
    }),
    [state],
  );

  const { data, isLoading, isError, refetch } = useAuditEvents(filter);
  const events = useMemo(() => data?.events ?? [], [data]);

  const exportCsv = async () => {
    setExporting(true);
    try {
      const blob = await governanceService.exportAuditCsv(filter);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'audit-trail.csv';
      a.click();
      URL.revokeObjectURL(url);
      toast.success(tr('Piste d’audit exportée', 'Audit trail exported'));
    } catch {
      toast.error(
        tr(
          'La piste d’audit n’a pas pu être exportée. Réessayez.',
          'The audit trail could not be exported. Try again.',
        ),
      );
    } finally {
      setExporting(false);
    }
  };

  const facets: Facet<AuditEvent>[] = useMemo(
    () => [
      {
        key: 'action',
        label: tr('Action', 'Action'),
        single: true,
        options: AUDIT_ACTIONS.map((a) => ({
          value: a,
          label: actionLabel(a, lang),
          color: ACTION_COLOR[a],
        })),
      },
      {
        key: 'entity_type',
        label: tr('Entité', 'Entity'),
        single: true,
        options: AUDIT_ENTITIES.map((e) => ({ value: e, label: entityLabel(e, lang) })),
      },
    ],
    [lang],
  ); // eslint-disable-line react-hooks/exhaustive-deps

  const columns: Column<AuditEvent>[] = useMemo(
    () => [
      {
        key: 'action',
        header: tr('Action', 'Action'),
        hideable: false,
        exportValue: (e) => e.action,
        render: (e) => (
          <span
            className="text-[11px] font-medium px-2 py-0.5 rounded-md"
            style={{ color: 'var(--fg-inverse)', background: ACTION_COLOR[e.action] }}
          >
            {actionLabel(e.action, lang)}
          </span>
        ),
      },
      {
        key: 'summary',
        header: tr('Résumé', 'Summary'),
        frozen: true,
        exportValue: (e) => e.summary || `${e.action} ${e.entity_type}`,
        render: (e) => (
          <span className="text-[13px] block max-w-[420px] truncate">{eventTitle(e, lang)}</span>
        ),
      },
      {
        key: 'entity',
        header: tr('Entité', 'Entity'),
        exportValue: (e) => e.entity_type,
        render: (e) => (
          <span className="text-[12px]" style={{ color: 'var(--fg-secondary)' }}>
            {entityLabel(e.entity_type, lang)}
          </span>
        ),
      },
      {
        key: 'actor',
        header: tr('Acteur', 'Actor'),
        exportValue: (e) => e.actor_email || e.actor_id || 'system',
        render: (e) => (
          <span className="text-[12px]" style={{ color: 'var(--fg-secondary)' }}>
            {e.actor_email || (e.actor_id ? e.actor_id.slice(0, 8) : tr('système', 'system'))}
          </span>
        ),
      },
      {
        key: 'ip',
        header: 'IP',
        defaultHidden: true,
        exportValue: (e) => e.ip_address ?? '',
        render: (e) => (
          <span className="text-[12px] mono" style={{ color: 'var(--fg-secondary)' }}>
            {e.ip_address ?? '—'}
          </span>
        ),
      },
      {
        key: 'seq',
        header: '#',
        defaultHidden: true,
        exportValue: (e) => String(e.sequence),
        // The position in the chain. Hidden by default — it matters when you are
        // reconciling an export, not when you are reading the day's activity.
        render: (e) => (
          <span className="text-[12px] mono" style={{ color: 'var(--fg-secondary)' }}>
            {e.sequence}
          </span>
        ),
      },
      {
        key: 'source',
        header: tr('Origine', 'Source'),
        defaultHidden: true,
        exportValue: (e) => e.source ?? '',
        render: (e) => (
          <span className="text-[12px] mono" style={{ color: 'var(--fg-secondary)' }}>
            {e.source ?? '—'}
          </span>
        ),
      },
      {
        key: 'when',
        header: tr('Quand', 'When'),
        exportValue: (e) => e.created_at,
        render: (e) => (
          <span className="text-[12px] mono" style={{ color: 'var(--fg-secondary)' }}>
            {fmt(e.created_at)}
          </span>
        ),
      },
    ],
    [lang],
  ); // eslint-disable-line react-hooks/exhaustive-deps

  const rowActions: RowAction<AuditEvent>[] = useMemo(
    () => [
      {
        key: 'diff',
        label: tr('Voir le détail', 'View details'),
        icon: FileClock,
        onSelect: (e) => setDetail(e),
      },
    ],
    [lang],
  ); // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <>
      {/* Integrity, retention and signed export sit above the list: what makes
          this a piece of evidence rather than a log. */}
      <AuditIntegrityPanel filter={filter} isAdmin={isAdmin} />

      <DataTable
        id="audit-trail"
        ariaLabel={tr('Piste d’audit', 'Audit trail')}
        rows={events}
        total={data?.total ?? events.length}
        columns={columns}
        rowKey={(e) => e.id}
        api={table}
        mode="server"
        loading={isLoading}
        error={isError}
        onRetry={() => void refetch()}
        facets={facets}
        searchPlaceholder={tr('Rechercher (résumé, entité…)', 'Search (summary, entity…)')}
        rowActions={rowActions}
        onRowClick={(e) => setDetail(e)}
        toolbarExtra={
          <Btn
            label={exporting ? tr('Export…', 'Exporting…') : tr('Exporter CSV', 'Export CSV')}
            icon={Download}
            onClick={exportCsv}
            disabled={exporting}
          />
        }
        minWidth={900}
        empty={
          <EmptyState
            variant="first-use"
            icon={FileClock}
            title={tr('La piste d’audit est vide', 'The audit trail is empty')}
            description={tr(
              'Chaque création, modification et suppression d’une entité auditée est enregistrée ici : qui, quoi, quand, et la valeur avant et après. Elle se remplit dès votre première action.',
              'Every create, update and delete on an audited entity is recorded here: who, what, when, and the value before and after. It fills up with your first action.',
            )}
          />
        }
      />
      {detail && <AuditDetailDrawer e={detail} onClose={() => setDetail(null)} />}
    </>
  );
}

// Before → After, field by field.
function AuditDetailDrawer({ e, onClose }: { e: AuditEvent; onClose: () => void }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const changed = e.changed_fields ?? [];

  return (
    <Drawer
      open
      onClose={onClose}
      size="lg"
      title={eventTitle(e, lang)}
      subtitle={`${entityLabel(e.entity_type, lang)} · ${e.actor_email || (e.actor_id ? e.actor_id.slice(0, 8) : tr('système', 'system'))} · ${fmt(e.created_at)}`}
      closeLabel={tr('Fermer', 'Close')}
    >
      {e.ip_address && (
        <p className="mb-4 text-[12px] text-fg-secondary">
          IP {e.ip_address}
          {e.user_agent ? ` · ${e.user_agent}` : ''}
        </p>
      )}
      <div className="text-[12.5px]">
        {changed.length > 0 ? (
          <div className="space-y-2">
            {changed.map((f) => (
              <div key={f} className="flex items-start gap-2 flex-wrap">
                <span className="mono font-medium" style={{ minWidth: 140 }}>
                  {f}
                </span>
                <span
                  className="mono px-1.5 rounded"
                  style={{
                    background: 'color-mix(in srgb, var(--critical) 12%, transparent)',
                    textDecoration: 'line-through',
                    opacity: 0.8,
                  }}
                >
                  {renderVal(e.before?.[f])}
                </span>
                <ArrowRight size={12} style={{ marginTop: 3, color: 'var(--fg-secondary)' }} />
                <span
                  className="mono px-1.5 rounded"
                  style={{ background: 'color-mix(in srgb, var(--low) 14%, transparent)' }}
                >
                  {renderVal(e.after?.[f])}
                </span>
              </div>
            ))}
          </div>
        ) : !e.after && !e.before ? (
          <p className="text-fg-secondary">
            {tr('Aucune valeur n’a été enregistrée.', 'No value was recorded.')}
          </p>
        ) : (
          <pre
            className="text-[11.5px] mono overflow-x-auto p-2 rounded"
            style={{ background: 'var(--bg-hover)' }}
          >
            {JSON.stringify(e.after ?? e.before ?? {}, null, 2)}
          </pre>
        )}
      </div>
    </Drawer>
  );
}

function renderVal(v: unknown): string {
  if (v === undefined || v === null) return '∅';
  if (typeof v === 'object') return JSON.stringify(v);
  return String(v);
}

// ---------------------------------------------------------------------------
// Approvals — the Maker-Checker inbox.
// ---------------------------------------------------------------------------
function ApprovalsView() {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const [statusFilter, setStatusFilter] = useState('pending');
  const { data: requests = [], isLoading } = useApprovals({
    status: statusFilter === 'all' ? undefined : statusFilter,
  });
  const [showSubmit, setShowSubmit] = useState(false);

  const FILTERS = [
    { id: 'pending', label: tr('En attente', 'Pending') },
    { id: 'approved', label: tr('Approuvés', 'Approved') },
    { id: 'rejected', label: tr('Rejetés', 'Rejected') },
    { id: 'expired', label: tr('Expirés', 'Expired') },
    { id: 'all', label: tr('Tous', 'All') },
  ];

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2 flex-wrap">
        {FILTERS.map((f) => (
          <Chip
            key={f.id}
            label={f.label}
            active={statusFilter === f.id}
            onClick={() => setStatusFilter(f.id)}
          />
        ))}
        <div className="flex-1" />
        <Btn
          label={tr('Demander une approbation', 'Request approval')}
          icon={Plus}
          primary
          onClick={() => setShowSubmit(true)}
        />
      </div>

      {isLoading && requests.length === 0 ? (
        <Card style={{ padding: 12 }}>
          <SkeletonRows rows={4} />
        </Card>
      ) : requests.length === 0 ? (
        <EmptyState
          variant="first-use"
          icon={ShieldCheck}
          title={tr('Rien à approuver', 'Nothing to approve')}
          description={tr(
            'Les demandes à valider arrivent ici. Personne n’approuve sa propre demande.',
            'Requests waiting for approval arrive here. Nobody approves their own request.',
          )}
        />
      ) : (
        <div className="space-y-3">
          {requests.map((r) => (
            <ApprovalCard key={r.id} req={r} />
          ))}
        </div>
      )}

      {showSubmit && <SubmitModal onClose={() => setShowSubmit(false)} />}
    </div>
  );
}

const numberOf = (v: unknown) => (typeof v === 'number' ? v : undefined);
const textOf = (v: unknown) => (typeof v === 'string' ? v : undefined);

/** Names of the workflow created with each organization, stored in French. */
const DEFAULT_NAMES: Record<string, string> = {
  "Acceptation d'un risque": 'riskAcceptance.workflow',
  'Responsable du risque': 'riskAcceptance.role.this_risk_owner',
  RSSI: 'riskAcceptance.role.rssi',
};
const nameOf = (name: string, t: (key: string) => string) =>
  Object.hasOwn(DEFAULT_NAMES, name) ? t(DEFAULT_NAMES[name]) : name;

/** The role after a step's name, in words, unless the name already says it. */
function approverRoleSuffix(name: string, role: string | undefined, t: (key: string) => string) {
  if (!role) return '';
  const label =
    role === 'this_risk_owner' || role === 'rssi' ? t(`riskAcceptance.role.${role}`) : role;
  return label === nameOf(name, t) ? '' : ` · ${label}`;
}

function ApprovalCard({ req }: { req: ApprovalRequest }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { t } = useI18n();
  const { decideApproval, cancelApproval } = useGovernanceMutations();
  const user = useAuthStore((s) => s.user);
  const [comment, setComment] = useState('');
  const [expanded, setExpanded] = useState(false);
  const [stepOrder, setStepOrder] = useState<number | null>(null);

  // The detail view answers "may I sign this, and why not" before the click,
  // instead of turning the question into a 403 afterwards.
  const { data: detail } = useApprovalDetail(req.status === 'pending' ? req.id : null);
  const progress = detail?.progress ?? [];
  const openSteps = progress.filter((p) => p.open);
  const parallel = req.mode === 'parallel';

  const decide = async (decision: 'approve' | 'reject') => {
    // A refusal without a reason leaves the requester knowing only that they
    // failed. The server refuses it too; catching it here saves a round trip
    // and says so next to the field.
    if (decision === 'reject' && !comment.trim()) {
      toast.error(
        tr(
          'Pour refuser, dites ce qui devrait changer.',
          'To refuse, say what would have to change.',
        ),
      );
      return;
    }
    try {
      const decided = await decideApproval.mutateAsync({
        id: req.id,
        input: {
          decision,
          comment: comment.trim() || undefined,
          step_order: parallel && stepOrder !== null ? stepOrder : undefined,
        },
      });
      if (decided.risk_accepted === false) {
        // The approval stands; the risk was moved meanwhile (#1985).
        toast.warning(t('riskAcceptance.approvedNotApplied'));
      } else {
        toast.success(
          decided.risk_accepted
            ? t('riskAcceptance.accepted')
            : decision === 'approve'
              ? tr('Étape approuvée', 'Step approved')
              : tr('Demande rejetée', 'Request rejected'),
        );
      }
      setComment('');
    } catch (err) {
      const e = err as { response?: { data?: { error?: string } } };
      toast.error(
        e.response?.data?.error ||
          tr(
            'Votre décision n’a pas pu être enregistrée. Réessayez.',
            'Your decision could not be saved. Try again.',
          ),
      );
    }
  };
  const cancel = async () => {
    try {
      await cancelApproval.mutateAsync(req.id);
      toast.success(tr('Annulée', 'Cancelled'));
    } catch {
      toast.error(
        tr(
          'La demande n’a pas pu être annulée. Réessayez.',
          'The request could not be cancelled. Try again.',
        ),
      );
    }
  };

  const isPending = req.status === 'pending';
  const isRequester = user?.id === req.requested_by;
  const canDecide = detail?.can_decide ?? false;

  // Deadlines are a promise; show how much of it is left.
  const hoursLeft = req.expires_at
    ? Math.round((new Date(req.expires_at).getTime() - Date.now()) / 3_600_000)
    : null;

  return (
    <Card style={{ padding: '14px 16px' }}>
      <div className="flex items-start gap-3 flex-wrap">
        <div className="flex-1 min-w-[240px]">
          <div className="flex items-center gap-2 flex-wrap">
            <span
              className="text-[11px] font-medium capitalize px-2 py-0.5 rounded-md"
              style={{
                color: STATUS_COLOR[req.status],
                background: `color-mix(in srgb, ${STATUS_COLOR[req.status]} 14%, transparent)`,
              }}
            >
              {req.status}
            </span>
            <span className="text-[14px] font-medium">{req.title}</span>
            {parallel && (
              <span
                className="text-[11px] font-medium px-1.5 py-0.5 rounded"
                style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
              >
                {tr('parallèle', 'parallel')}
              </span>
            )}
            {isPending && hoursLeft !== null && (
              <span
                className="text-[11px] font-medium px-1.5 py-0.5 rounded"
                style={{
                  background: `color-mix(in srgb, ${hoursLeft <= 12 ? 'var(--critical)' : 'var(--medium)'} 14%, transparent)`,
                  color: hoursLeft <= 12 ? 'var(--critical)' : 'var(--medium)',
                }}
              >
                {hoursLeft > 0
                  ? tr(`expire dans ${hoursLeft} h`, `expires in ${hoursLeft}h`)
                  : tr('expiré', 'expired')}
              </span>
            )}
          </div>
          <div className="text-[12px] mt-1" style={{ color: 'var(--fg-secondary)' }}>
            {nameOf(req.workflow_name ?? '', t)} ·{' '}
            {detail?.request_type_info
              ? lang === 'fr'
                ? detail.request_type_info.label
                : detail.request_type_info.label_en
              : `${req.entity_type}${req.action ? `/${req.action}` : ''}`}
            {' · '}
            {tr('demandé par', 'by')}{' '}
            <People
              showEmail
              of={[
                {
                  id: req.requested_by,
                  email: req.requested_by_email,
                  name: req.requested_by_email || req.requested_by.slice(0, 8),
                },
              ]}
              size={18}
            />
          </div>

          {req.entity_type === 'risk_acceptance' && (
            <div
              className="flex flex-col gap-1 mt-2 text-[12.5px] text-ink-soft"
              data-testid="acceptance-request"
            >
              {req.description && (
                <p className="m-0 whitespace-pre-wrap break-words text-ink">{req.description}</p>
              )}
              <AcceptanceTerms
                months={numberOf(req.payload?.acceptance_months)}
                measures={textOf(req.payload?.compensating_measures)}
              />
              <Link
                to={`/risks?focus=${req.entity_id}`}
                className="self-start font-medium text-accent-strong hover:underline"
              >
                {t('riskAcceptance.openRisk')}
              </Link>
            </div>
          )}

          {/* Step chain, with each step's real quorum standing. */}
          <div className="flex items-center gap-1.5 mt-2 flex-wrap">
            {(progress.length > 0
              ? progress
              : req.steps.map((st, i) => ({
                  order: i,
                  name: st.name,
                  approver_role: st.approver_role,
                  required_approvals: st.min_approvals,
                  approvals: 0,
                  satisfied: i < req.current_step,
                  rejected: false,
                  open: i === req.current_step && isPending,
                  approvers: [],
                }))
            ).map((p, i, arr) => (
              <span key={p.order} className="inline-flex items-center gap-1.5">
                <span
                  className="text-[11px] px-2 py-0.5 rounded-md"
                  style={{
                    border: '1px solid var(--border-strong)',
                    background: p.satisfied
                      ? 'color-mix(in srgb, var(--success) 16%, transparent)'
                      : p.open
                        ? 'color-mix(in srgb, var(--accent) 16%, transparent)'
                        : 'transparent',
                    fontWeight: p.open ? 500 : 400,
                  }}
                  title={p.approvers && p.approvers.length > 0 ? p.approvers.join(', ') : undefined}
                >
                  {p.satisfied && <Check size={11} className="inline mr-0.5" />}
                  {nameOf(p.name, t)}
                  {approverRoleSuffix(p.name, p.approver_role, t)}
                  {p.required_approvals > 1 ? ` ${p.approvals}/${p.required_approvals}` : ''}
                </span>
                <People
                  showEmail
                  of={(p.approvers ?? []).map((a) => (a.includes('@') ? { email: a } : { id: a }))}
                  size={20}
                  empty={null}
                  className="text-[12px] text-ink-soft"
                />
                {!parallel && i < arr.length - 1 && (
                  <ChevronRight size={12} style={{ color: 'var(--fg-secondary)' }} />
                )}
              </span>
            ))}
          </div>
        </div>
      </div>

      {isPending && (
        <div className="mt-3">
          {/* Why the buttons are (or are not) available — stated, not implied. */}
          {detail && (
            <p
              className="text-[12px] mb-2"
              style={{ color: canDecide ? 'var(--fg-secondary)' : 'var(--medium)' }}
            >
              {detail.verdict.reason}
              {detail.verdict.via_delegation && ` (${tr('par délégation', 'by delegation')})`}
            </p>
          )}
          <div className="flex items-center gap-2 flex-wrap">
            {parallel && openSteps.length > 1 && (
              <select
                value={stepOrder ?? openSteps[0]?.order ?? 0}
                onChange={(e) => setStepOrder(Number(e.target.value))}
                className="h-9 px-2 rounded-[9px] text-[13px]"
                style={{
                  border: '1px solid var(--border-strong)',
                  background: 'var(--bg)',
                  color: 'var(--fg-primary)',
                }}
              >
                {openSteps.map((p) => (
                  <option key={p.order} value={p.order}>
                    {p.name}
                  </option>
                ))}
              </select>
            )}
            <input
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder={tr(
                'Commentaire (obligatoire pour refuser)',
                'Comment (required to refuse)',
              )}
              className="flex-1 min-w-[160px] h-9 px-2.5 rounded-[9px] bg-transparent text-[13px]"
              style={{ border: '1px solid var(--border-strong)' }}
            />
            <Btn
              label={tr('Approuver', 'Approve')}
              icon={Check}
              primary
              onClick={() => decide('approve')}
              disabled={!canDecide}
            />
            <Btn
              label={tr('Rejeter', 'Reject')}
              icon={X}
              onClick={() => decide('reject')}
              disabled={!canDecide}
            />
            {isRequester && <Btn label={tr('Annuler', 'Cancel')} onClick={cancel} />}
          </div>
        </div>
      )}

      {(req.decisions?.length ?? 0) > 0 && (
        <button
          className="text-[12px] mt-2 inline-flex items-center gap-1"
          style={{ color: 'var(--fg-secondary)' }}
          onClick={() => setExpanded((x) => !x)}
          aria-expanded={expanded}
          aria-controls={`decisions-${req.id}`}
        >
          <Clock size={12} /> {req.decisions.length} {tr('décision(s)', 'decision(s)')}{' '}
          {expanded ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
        </button>
      )}
      {(req.decisions?.length ?? 0) > 0 && (
        <Collapse id={`decisions-${req.id}`} open={expanded} className="pt-2 space-y-1 pl-5">
          {req.decisions.map((d, i) => (
            <div key={i} className="text-[12px]" style={{ color: 'var(--fg-secondary)' }}>
              <span
                style={{
                  color: d.decision === 'approve' ? 'var(--success)' : 'var(--danger)',
                  fontWeight: 500,
                }}
              >
                {d.decision}
              </span>{' '}
              · {tr('étape', 'step')} {d.step_order + 1} ·{' '}
              <People
                showEmail
                of={[
                  {
                    id: d.approver_id,
                    email: d.approver_email,
                    name: d.approver_email || d.approver_id.slice(0, 8),
                  },
                ]}
                size={18}
              />{' '}
              · {fmt(d.decided_at)}
              {d.comment ? ` · “${d.comment}”` : ''}
            </div>
          ))}
        </Collapse>
      )}
    </Card>
  );
}

export function SubmitModal({ onClose }: { onClose: () => void }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { submitApproval } = useGovernanceMutations();
  const { data: requestTypes = [] } = useRequestTypes();
  const [requestType, setRequestType] = useState('risk_acceptance');
  const type = requestTypes.find((r) => r.key === requestType);
  const entityType = type?.entity_type ?? requestType;
  const action = type?.action;
  const [entityId, setEntityId] = useState('');
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [attempted, setAttempted] = useState(false);
  const missing = missingFields(approvalSchema, { title });

  const submit = async () => {
    setAttempted(true);
    if (Object.keys(missing).length > 0) return;
    try {
      await submitApproval.mutateAsync({
        entity_type: entityType,
        action: action || undefined,
        entity_id: entityId || undefined,
        title,
        description: description || undefined,
      });
      toast.success(tr('Demande soumise', 'Request submitted'));
      onClose();
    } catch (err) {
      const e = err as { response?: { data?: { error?: string } } };
      toast.error(
        e.response?.data?.error ||
          tr(
            'La demande n’a pas pu être envoyée. Réessayez.',
            'The request could not be sent. Try again.',
          ),
      );
    }
  };

  return (
    <ModalShell
      title={tr('Demander une approbation', 'Request approval')}
      onClose={onClose}
      onSubmit={submit}
      submitLabel={tr('Soumettre', 'Submit')}
    >
      <div>
        <label htmlFor="approval-type" className="text-[12px] font-medium">
          {tr('Que faut-il approuver ?', 'What needs approval?')}
        </label>
        <select
          id="approval-type"
          value={requestType}
          onChange={(e) => {
            setRequestType(e.target.value);
            setEntityId('');
          }}
          className={controlClasses('default', 'mt-1 h-(--control-h-md) text-sm')}
        >
          {requestTypes.map((r) => (
            <option key={r.key} value={r.key}>
              {lang === 'fr' ? r.label : r.label_en}
            </option>
          ))}
        </select>
      </div>
      {entityType.startsWith('risk') && (
        <RiskChoice value={entityId} onChange={setEntityId} invalid={false} />
      )}
      <Field
        label={tr('Titre', 'Title')}
        value={title}
        onChange={setTitle}
        error={attempted ? missing.title : undefined}
        placeholder={tr('Accepter le risque résiduel Log4Shell', 'Accept Log4Shell residual risk')}
      />
      <Field
        label={tr('Description', 'Description')}
        value={description}
        onChange={setDescription}
        textarea
      />
    </ModalShell>
  );
}

// ---------------------------------------------------------------------------
// Delegations
// ---------------------------------------------------------------------------
function DelegationsView() {
  const { t, locale } = useI18n();
  const { data: catalog } = useRbacCatalog();
  /** What was lent, in the catalogue's words; a long list is counted. */
  const delegatedRights = (perms: string[]) => {
    if (perms.includes('*')) return t('delegation.all');
    if (perms.length > 3) return t('delegation.more', { count: perms.length });
    return perms
      .map((p) => permissionLabel(catalog, p, locale) ?? t('delegation.unlisted'))
      .join(', ');
  };
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { data: delegations = [], isLoading } = useDelegations();
  const { revokeDelegation } = useGovernanceMutations();
  const [showCreate, setShowCreate] = useState(false);

  const { ask, dialog } = useConfirm();
  const revoke = async (d: Delegation) => {
    const ok = await ask({
      title: tr('Révoquer cette délégation ?', 'Revoke this delegation?'),
      description: tr(
        'La personne perd tout de suite les droits confiés.',
        'The person loses the rights you lent right away.',
      ),
      confirmLabel: tr('Révoquer', 'Revoke'),
    });
    if (!ok) return;
    try {
      await revokeDelegation.mutateAsync(d.id);
      toast.success(tr('Révoquée', 'Revoked'));
    } catch {
      toast.error(
        tr(
          'La délégation n’a pas pu être révoquée. Réessayez.',
          'The delegation could not be revoked. Try again.',
        ),
      );
    }
  };

  return (
    <div className="space-y-3">
      {dialog}
      <div className="flex items-center justify-between flex-wrap gap-2">
        <div className="text-[12.5px]" style={{ color: 'var(--fg-secondary)' }}>
          {tr(
            'Confiez temporairement vos droits à un collègue (absence, congés).',
            'Temporarily hand your rights to a colleague (leave, absence).',
          )}
        </div>
        <Btn
          label={tr('Nouvelle délégation', 'New delegation')}
          icon={UserPlus}
          primary
          onClick={() => setShowCreate(true)}
        />
      </div>

      {isLoading && delegations.length === 0 ? (
        <Card style={{ padding: 12 }}>
          <SkeletonRows rows={3} />
        </Card>
      ) : delegations.length === 0 ? (
        <EmptyState
          variant="first-use"
          icon={UserPlus}
          title={tr('Aucune délégation', 'No delegations')}
          description={tr(
            'Une délégation confie vos droits à un collègue pour un temps, un congé par exemple. Elle expire d’elle-même à la date de fin.',
            'A delegation hands your rights to a colleague for a while, during leave for instance. It expires on its own end date.',
          )}
        />
      ) : (
        <Card style={{ padding: 0, overflow: 'hidden' }}>
          {delegations.map((d) => (
            <div
              key={d.id}
              className="flex items-center gap-3 px-4 py-3 flex-wrap"
              style={{ borderBottom: '1px solid var(--border)' }}
            >
              <span
                className="text-[11px] font-medium capitalize px-2 py-0.5 rounded-md"
                style={{
                  color: STATUS_COLOR[d.status],
                  background: `color-mix(in srgb, ${STATUS_COLOR[d.status]} 14%, transparent)`,
                }}
              >
                {d.status}
              </span>
              <div className="flex-1 min-w-[200px]">
                <div className="text-[13px]">
                  <span className="font-medium">
                    {d.delegator_email || d.delegator_id.slice(0, 8)}
                  </span>
                  <ArrowRight
                    size={12}
                    className="inline mx-1.5"
                    style={{ color: 'var(--fg-secondary)' }}
                  />
                  <span className="font-medium">
                    {d.delegate_email || d.delegate_id.slice(0, 8)}
                  </span>
                </div>
                <div className="text-[12px] mt-0.5" style={{ color: 'var(--fg-secondary)' }}>
                  {delegatedRights(d.permissions)} · {fmt(d.starts_at)} → {fmt(d.ends_at)}
                  {d.reason ? ` · ${d.reason}` : ''}
                </div>
              </div>
              {d.status === 'active' && (
                <Btn label={tr('Révoquer', 'Revoke')} icon={Trash2} onClick={() => revoke(d)} />
              )}
            </div>
          ))}
        </Card>
      )}

      {showCreate && <CreateDelegationModal onClose={() => setShowCreate(false)} />}
    </div>
  );
}

export function CreateDelegationModal({ onClose }: { onClose: () => void }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { t, locale } = useI18n();
  const { can } = usePermissions();
  const { data: catalog } = useRbacCatalog();
  const { createDelegation } = useGovernanceMutations();
  const [delegateId, setDelegateId] = useState<string | null>(null);
  // Lending every right is a choice to make, not one to miss. '*' is what the API
  // calls it.
  const [everything, setEverything] = useState(false);
  const [picked, setPicked] = useState<string[]>([]);
  // One can only lend what one holds.
  const lendable = (catalog?.permissions ?? []).filter((p) => can(p.key));
  const [reason, setReason] = useState('');
  const [endsAt, setEndsAt] = useState('');
  const [attempted, setAttempted] = useState(false);
  const errorsId = useId();
  const perms = everything ? ['*'] : picked;
  const missing = missingFields(delegationSchema, { delegateId, permissions: perms, endsAt });
  const errorId = (field: string) =>
    attempted && missing[field] ? `${errorsId}-${field}` : undefined;

  const submit = async () => {
    setAttempted(true);
    if (!delegateId || Object.keys(missing).length > 0) return;
    try {
      await createDelegation.mutateAsync({
        delegate_id: delegateId,
        permissions: perms,
        reason: reason || undefined,
        ends_at: new Date(endsAt).toISOString(),
      });
      toast.success(tr('Délégation créée', 'Delegation created'));
      onClose();
    } catch (err) {
      const e = err as { response?: { data?: { error?: string } } };
      toast.error(
        e.response?.data?.error ||
          tr(
            'La délégation n’a pas pu être créée. Réessayez.',
            'The delegation could not be created. Try again.',
          ),
      );
    }
  };

  return (
    <ModalShell
      title={tr('Nouvelle délégation', 'New delegation')}
      onClose={onClose}
      onSubmit={submit}
      submitLabel={tr('Créer', 'Create')}
    >
      <div>
        <div className="text-[12px] font-medium mb-1">{t('delegation.who')}</div>
        <UserPicker
          value={delegateId}
          onChange={setDelegateId}
          placeholder={tr('Choisir une personne', 'Pick a person')}
          className="w-full"
          errorId={errorId('delegateId')}
        />
        <FieldError id={errorId('delegateId')} message={missing.delegateId} />
      </div>
      <fieldset className="p-0 border-0">
        <legend className="text-[12px] font-medium p-0 mb-1.5">{t('delegation.scope')}</legend>
        {[true, false].map((all) => (
          <label key={String(all)} className="flex items-center gap-2 h-8 text-[13px]">
            <input
              type="radio"
              name="delegation-scope"
              checked={everything === all}
              onChange={() => setEverything(all)}
              className="accent-(--accent)"
            />
            {t(all ? 'delegation.all' : 'delegation.some')}
          </label>
        ))}
        {!everything && (
          <div
            role="group"
            aria-label={t('delegation.pick')}
            aria-describedby={errorId('permissions')}
            data-invalid={errorId('permissions') ? true : undefined}
            className={`mt-1.5 max-h-[220px] overflow-y-auto rounded-lg border bg-surface-0 px-3 py-1.5 ${
              errorId('permissions') ? 'border-danger' : 'border-transparent'
            }`}
          >
            {lendable.map((p) => (
              <label key={p.key} className="flex items-center gap-2 min-h-8 text-[13px]">
                <input
                  type="checkbox"
                  checked={picked.includes(p.key)}
                  onChange={(e) =>
                    setPicked((cur) =>
                      e.target.checked ? [...cur, p.key] : cur.filter((k) => k !== p.key),
                    )
                  }
                  className="accent-(--accent)"
                />
                {locale === 'fr' ? p.label_fr : p.label_en}
              </label>
            ))}
          </div>
        )}
        <FieldError id={errorId('permissions')} message={missing.permissions} />
      </fieldset>
      <Field
        label={tr('Raison', 'Reason')}
        value={reason}
        onChange={setReason}
        placeholder={tr('Congés annuels', 'Annual leave')}
      />
      <div>
        <label htmlFor="delegation-end" className="text-[12px] font-medium">
          {tr('Fin de la délégation', 'Delegation ends')}
        </label>
        <input
          id="delegation-end"
          type="datetime-local"
          value={endsAt}
          onChange={(e) => setEndsAt(e.target.value)}
          aria-invalid={errorId('endsAt') ? true : undefined}
          aria-describedby={errorId('endsAt')}
          className={controlClasses(
            errorId('endsAt') ? 'invalid' : 'default',
            'mt-1 h-(--control-h-md) text-sm',
          )}
        />
        <FieldError id={errorId('endsAt')} message={missing.endsAt} />
      </div>
    </ModalShell>
  );
}

// ---------------------------------------------------------------------------
// Workflows (admin config)
// ---------------------------------------------------------------------------
function WorkflowsView() {
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { data: workflows = [], isLoading } = useWorkflows();
  const { deleteWorkflow } = useGovernanceMutations();
  const [showCreate, setShowCreate] = useState(false);

  const { ask, dialog } = useConfirm();
  const remove = async (w: ApprovalWorkflow) => {
    const ok = await ask({
      title: tr(`Supprimer « ${w.name} » ?`, `Delete "${w.name}"?`),
      description: tr('Cette action est définitive.', 'This cannot be undone.'),
      confirmLabel: tr('Supprimer', 'Delete'),
    });
    if (!ok) return;
    try {
      await deleteWorkflow.mutateAsync(w.id);
      toast.success(tr('Supprimé', 'Deleted'));
    } catch {
      toast.error(
        tr(
          'Le workflow n’a pas pu être supprimé. Réessayez.',
          'The workflow could not be deleted. Try again.',
        ),
      );
    }
  };

  return (
    <div className="space-y-3">
      {dialog}
      <div className="flex items-center justify-between flex-wrap gap-2">
        <div className="text-[12.5px]" style={{ color: 'var(--fg-secondary)' }}>
          {tr(
            'Définissez des chaînes d’approbation (ex : accepter un risque = propriétaire + CISO).',
            'Define approval chains (e.g. accept a risk = owner + CISO).',
          )}
        </div>
        <Btn
          label={tr('Nouveau workflow', 'New workflow')}
          icon={Plus}
          primary
          onClick={() => setShowCreate(true)}
        />
      </div>

      {isLoading && workflows.length === 0 ? (
        <Card style={{ padding: 12 }}>
          <SkeletonRows rows={3} />
        </Card>
      ) : workflows.length === 0 ? (
        <EmptyState
          variant="first-use"
          icon={Scale}
          title={tr('Aucun workflow', 'No workflows')}
          description={tr(
            'Un workflow impose une chaîne d’approbations sur une action sensible (accepter un risque, par exemple) : à chaque étape, un rôle habilité doit signer.',
            'A workflow requires a chain of approvals for a sensitive action (accepting a risk, for example): at each step, someone with an allowed role must sign off.',
          )}
        />
      ) : (
        <div className="space-y-3">
          {workflows.map((w) => (
            <Card key={w.id} style={{ padding: '14px 16px' }}>
              <div className="flex items-start gap-3 flex-wrap">
                <div className="flex-1 min-w-[240px]">
                  <div className="flex items-center gap-2">
                    <span className="text-[14px] font-medium">{nameOf(w.name, t)}</span>
                    {!w.enabled && (
                      <span
                        className="text-[11px] px-2 py-0.5 rounded-md"
                        style={{
                          border: '1px solid var(--border-strong)',
                          color: 'var(--fg-secondary)',
                        }}
                      >
                        {tr('désactivé', 'disabled')}
                      </span>
                    )}
                  </div>
                  <div className="flex items-center gap-2 mt-0.5 flex-wrap">
                    <span className="text-[12px] mono" style={{ color: 'var(--fg-secondary)' }}>
                      {w.entity_type}
                      {w.action ? `/${w.action}` : ''}
                    </span>
                    <span
                      className="text-[11px] px-1.5 py-0.5 rounded"
                      style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
                    >
                      {w.mode === 'parallel'
                        ? tr('parallèle', 'parallel')
                        : tr('séquentiel', 'sequential')}
                    </span>
                    {w.expires_in_hours > 0 && (
                      <span
                        className="text-[11px] px-1.5 py-0.5 rounded"
                        style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
                      >
                        {tr(
                          `expire après ${w.expires_in_hours} h`,
                          `expires after ${w.expires_in_hours}h`,
                        )}
                      </span>
                    )}
                  </div>
                  <div className="flex items-center gap-1.5 mt-2 flex-wrap">
                    {w.steps.map((s: WorkflowStep, i) => (
                      <span key={i} className="inline-flex items-center gap-1.5">
                        <span
                          className="text-[11px] px-2 py-0.5 rounded-md"
                          style={{ border: '1px solid var(--border-strong)' }}
                        >
                          {nameOf(s.name, t)}
                          {approverRoleSuffix(s.name, s.approver_role, t)}
                          {s.min_approvals > 1 ? ` ×${s.min_approvals}` : ''}
                        </span>
                        {i < w.steps.length - 1 && (
                          <ChevronRight size={12} style={{ color: 'var(--fg-secondary)' }} />
                        )}
                      </span>
                    ))}
                  </div>
                </div>
                <Btn label={tr('Supprimer', 'Delete')} icon={Trash2} onClick={() => remove(w)} />
              </div>
            </Card>
          ))}
        </div>
      )}

      {showCreate && <CreateWorkflowModal onClose={() => setShowCreate(false)} />}
    </div>
  );
}

export function CreateWorkflowModal({ onClose }: { onClose: () => void }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { createWorkflow } = useGovernanceMutations();
  const { data: requestTypes = [] } = useRequestTypes();
  const [name, setName] = useState('');
  // The catalogue is the shared vocabulary; picking a type fills in the
  // (entity_type, action) pair the submit path matches on, so a workflow cannot
  // end up bound to a pair nothing ever submits.
  const [requestType, setRequestType] = useState('risk_acceptance');
  const [mode, setMode] = useState<'sequential' | 'parallel'>('sequential');
  const [expiresInHours, setExpiresInHours] = useState(0);
  const [steps, setSteps] = useState<
    Array<{ name: string; approver_role: string; min_approvals: number; quorum_percent?: number }>
  >([
    {
      name: tr('Propriétaire du risque', 'Risk owner'),
      approver_role: 'this_risk_owner',
      min_approvals: 1,
    },
    { name: tr('Validation du RSSI', 'CISO approval'), approver_role: 'rssi', min_approvals: 1 },
  ]);
  const selectedType = requestTypes.find((r) => r.key === requestType);

  const addStep = () => setSteps((s) => [...s, { name: '', approver_role: '', min_approvals: 1 }]);
  const removeStep = (i: number) => setSteps((s) => s.filter((_, idx) => idx !== i));
  const setStep = (
    i: number,
    patch: Partial<{
      name: string;
      approver_role: string;
      min_approvals: number;
      quorum_percent: number;
    }>,
  ) => setSteps((s) => s.map((st, idx) => (idx === i ? { ...st, ...patch } : st)));

  const [attempted, setAttempted] = useState(false);
  const stepsErrorId = useId();
  const clean = steps.filter((s) => s.name.trim() || s.approver_role.trim());
  const missing = missingFields(workflowSchema, { name, steps: clean });
  const stepsMissing = attempted && Boolean(missing.steps);

  const submit = async () => {
    setAttempted(true);
    if (Object.keys(missing).length > 0) return;
    try {
      await createWorkflow.mutateAsync({
        name,
        request_type: requestType,
        entity_type: selectedType?.entity_type ?? requestType,
        action: selectedType?.action,
        mode,
        expires_in_hours: expiresInHours,
        steps: clean,
      });
      toast.success(tr('Workflow créé', 'Workflow created'));
      onClose();
    } catch (err) {
      const e = err as { response?: { data?: { error?: string } } };
      toast.error(
        planCapErrorMessage(err, lang) ??
          (e.response?.data?.error ||
            tr(
              'Le workflow n’a pas pu être créé. Réessayez.',
              'The workflow could not be created. Try again.',
            )),
      );
    }
  };

  return (
    <ModalShell
      title={tr('Nouveau workflow', 'New workflow')}
      onClose={onClose}
      onSubmit={submit}
      submitLabel={tr('Créer', 'Create')}
    >
      {/* D-078: the plan caps approval workflows. */}
      <PlanCapNotice limitKey="approval_workflows" showUsage />
      <Field
        label={tr('Nom', 'Name')}
        value={name}
        onChange={setName}
        error={attempted ? missing.name : undefined}
        placeholder={tr('Acceptation de risque', 'Risk acceptance')}
      />
      <div>
        <label htmlFor="workflow-type" className="text-[12px] font-medium">
          {tr('Type de demande', 'Request type')}
        </label>
        <select
          id="workflow-type"
          value={requestType}
          onChange={(e) => {
            const next = e.target.value;
            setRequestType(next);
            // Only a risk has an owner to ask.
            const [from, to] =
              next === 'risk_acceptance'
                ? ['manager', 'this_risk_owner']
                : ['this_risk_owner', 'manager'];
            setSteps((all) =>
              all.map((s) => (s.approver_role === from ? { ...s, approver_role: to } : s)),
            );
          }}
          className={controlClasses('default', 'mt-1 h-(--control-h-md) text-sm')}
        >
          {requestTypes.map((r) => (
            <option key={r.key} value={r.key}>
              {lang === 'fr' ? r.label : r.label_en}
            </option>
          ))}
        </select>
        {selectedType && (
          <p className="text-[11.5px] mt-1" style={{ color: 'var(--fg-secondary)' }}>
            {selectedType.description}
            {selectedType.linked_to_lifecycle && <> {selectedType.linked_to_lifecycle}</>}
          </p>
        )}
      </div>

      <div className="flex gap-2">
        <div className="flex-1">
          <label htmlFor="workflow-flow" className="text-[12px] font-medium">
            {tr('Déroulement', 'Flow')}
          </label>
          <select
            id="workflow-flow"
            value={mode}
            onChange={(e) => setMode(e.target.value as 'sequential' | 'parallel')}
            className={controlClasses('default', 'mt-1 h-(--control-h-md) text-sm')}
          >
            <option value="sequential">
              {tr('Une étape après l’autre', 'One step after another')}
            </option>
            <option value="parallel">
              {tr('Toutes les étapes en même temps', 'Every step at once')}
            </option>
          </select>
        </div>
        <div className="w-[170px]">
          <label htmlFor="workflow-expiry" className="text-[12px] font-medium">
            {tr('Expire après (h)', 'Expires after (h)')}
          </label>
          <input
            id="workflow-expiry"
            type="number"
            min={0}
            value={expiresInHours}
            onChange={(e) => setExpiresInHours(Math.max(0, Number(e.target.value) || 0))}
            className={controlClasses('default', 'mt-1 h-(--control-h-md) text-sm')}
          />
        </div>
      </div>
      <p className="text-[11.5px] -mt-2" style={{ color: 'var(--fg-secondary)' }}>
        {tr(
          'Laissez 0 pour ne jamais expirer. Passé le délai, la demande est close comme expirée, sans être refusée.',
          'Leave 0 to never expire. After the delay the request closes as expired, without being refused.',
        )}
      </p>
      <div
        role="group"
        aria-labelledby={`${stepsErrorId}-label`}
        aria-describedby={stepsMissing ? stepsErrorId : undefined}
        data-invalid={stepsMissing && steps.length === 0 ? true : undefined}
      >
        <div className="flex items-center justify-between">
          <span id={`${stepsErrorId}-label`} className="text-[12px] font-medium">
            {tr('Étapes d’approbation', 'Approval steps')}
          </span>
          <button
            type="button"
            onClick={addStep}
            className="text-[12px] inline-flex items-center gap-1"
            style={{ color: 'var(--accent-500)' }}
          >
            <Plus size={12} /> {tr('Ajouter', 'Add')}
          </button>
        </div>
        <div className="space-y-2 mt-1">
          {steps.map((s, i) => (
            <div key={i} className="flex items-center gap-1.5">
              <span
                className="mono text-[12px]"
                style={{ color: 'var(--fg-secondary)', width: 18 }}
              >
                {i + 1}
              </span>
              <input
                value={s.name}
                onChange={(e) => setStep(i, { name: e.target.value })}
                placeholder={tr('Nom de l’étape', 'Step name')}
                aria-label={tr(`Nom de l’étape ${i + 1}`, `Name of step ${i + 1}`)}
                aria-invalid={(stepsMissing && i === 0) || undefined}
                aria-describedby={stepsMissing && i === 0 ? stepsErrorId : undefined}
                className={controlClasses(
                  stepsMissing && i === 0 ? 'invalid' : 'default',
                  'flex-1 h-(--control-h-md) text-sm',
                )}
              />
              <input
                value={s.approver_role}
                onChange={(e) => setStep(i, { approver_role: e.target.value })}
                placeholder={tr('rôle', 'role')}
                aria-label={tr(`Rôle de l’étape ${i + 1}`, `Role for step ${i + 1}`)}
                className={controlClasses('default', 'w-24 h-(--control-h-md) text-sm')}
              />
              <input
                type="number"
                min={1}
                value={s.min_approvals}
                title={tr('Nombre de signatures requises', 'Signatures required')}
                aria-label={tr(
                  `Signatures requises à l’étape ${i + 1}`,
                  `Signatures for step ${i + 1}`,
                )}
                onChange={(e) =>
                  setStep(i, { min_approvals: Math.max(1, Number(e.target.value) || 1) })
                }
                className={controlClasses('default', 'w-14 h-(--control-h-md) text-sm')}
              />
              <button
                type="button"
                onClick={() => removeStep(i)}
                aria-label={tr(`Retirer l’étape ${i + 1}`, `Remove step ${i + 1}`)}
                className="flex h-8 w-8 items-center justify-center rounded-full text-ink-muted hover:bg-hover hover:text-danger-text"
              >
                <X size={14} />
              </button>
            </div>
          ))}
        </div>
        <FieldError id={stepsMissing ? stepsErrorId : undefined} message={missing.steps} />
      </div>
    </ModalShell>
  );
}

// ---------------------------------------------------------------------------
// Small shared bits
// ---------------------------------------------------------------------------
/** Why a field is refused. Shown, and read out, only once it has an id. */
function FieldError({ id, message }: { id?: string; message?: string }) {
  const { t } = useI18n();
  if (!id || !message) return null;
  return (
    <p id={id} role="alert" className="m-0 mt-1 text-xs text-danger-text">
      {t(message)}
    </p>
  );
}

function Field({
  label,
  value,
  onChange,
  placeholder,
  textarea,
  error,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  textarea?: boolean;
  /** Why the value is refused, as a translation key. */
  error?: string;
}) {
  const id = useId();
  const errorId = error ? `${id}-error` : undefined;
  return (
    <div>
      <label htmlFor={id} className="text-[12px] font-medium">
        {label}
      </label>
      {textarea ? (
        <textarea
          id={id}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
          rows={3}
          className={controlClasses('default', 'mt-1 py-2 text-sm')}
        />
      ) : (
        <input
          id={id}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
          aria-invalid={error ? true : undefined}
          aria-describedby={errorId}
          className={controlClasses(
            error ? 'invalid' : 'default',
            'mt-1 h-(--control-h-md) text-sm',
          )}
        />
      )}
      <FieldError id={errorId} message={error} />
    </div>
  );
}

function ModalShell({
  title,
  onClose,
  onSubmit,
  submitLabel,
  children,
}: {
  title: string;
  onClose: () => void;
  onSubmit: () => Promise<void>;
  submitLabel: string;
  children: React.ReactNode;
}) {
  const formId = useId();
  const formRef = useRef<HTMLFormElement>(null);
  const [busy, setBusy] = useState(false);
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  return (
    <Modal
      open
      onClose={onClose}
      title={title}
      closeLabel={tr('Fermer', 'Close')}
      footer={
        <>
          <Btn label={tr('Annuler', 'Cancel')} onClick={onClose} />
          <Button type="submit" form={formId} variant="primary" loading={busy}>
            {submitLabel}
          </Button>
        </>
      }
    >
      <form
        id={formId}
        ref={formRef}
        noValidate
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault();
          if (busy) return;
          setBusy(true);
          void onSubmit().finally(() => {
            setBusy(false);
            focusFirstInvalid(formRef.current);
          });
        }}
        onKeyDown={(e) => {
          // Enter in a search box looks for somebody, it does not send the form.
          const el = e.target as HTMLElement;
          if (e.key === 'Enter' && el.matches('input[type="search"], [role="combobox"]'))
            e.preventDefault();
        }}
      >
        {children}
      </form>
    </Modal>
  );
}
