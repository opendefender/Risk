// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

import { useEffect, useId, useMemo, useState } from 'react';
import { motion, AnimatePresence } from '../../shared/motion';
import {
  FileText,
  Download,
  CheckCircle2,
  Trash2,
  AlertTriangle,
  ShieldAlert,
  ScrollText,
} from 'lucide-react';
import { AlertDialog, Button, cn } from '../../shared/ds';
import { useFormat, useI18n } from '../../hooks/useI18n';
import { ProgressState } from '../../shared/ProgressState';
import { PageFrame, PageHeader } from '../../shared/ui';
import { currencyLabel, rateLine } from '../financial/money';
import { useBoardReports, useBoardReport } from './useBoardReports';
import type { BoardReport, BoardLocale, Exposure } from '../../types/board';

/** The exposure a report carries, worded as in its PDF: the amount and how many
 *  risks it adds up, or "not quantified" and how many are left to quantify. A
 *  report from before ADR 0019 has no snapshot and no amount to show. */
function useExposure() {
  const { t, locale } = useI18n();
  const fmt = useFormat();
  return (e: Exposure | null) => {
    if (!e) {
      return {
        value: t('boardReport.exposure.none'),
        note: t('boardReport.exposure.oldMethod'),
        detail: t('boardReport.exposure.oldMethodDetail'),
      };
    }
    if (e.amount === null) {
      return {
        value: t('boardReport.exposure.none'),
        note: t('boardReport.exposure.toQuantify', { count: e.total_risks - e.quantified_risks }),
        detail: undefined,
      };
    }
    return {
      value: fmt.currency(Math.round(e.amount), { currency: e.currency, fractionDigits: 0 }),
      note: t('financial.coverage', { count: e.quantified_risks, total: e.total_risks }),
      detail:
        currencyLabel(e.currency) === 'FCFA'
          ? undefined
          : rateLine(t, locale, {
              currency: e.currency,
              rate_xaf: e.fx_rate_xaf,
              as_of: e.fx_as_of,
              source: e.fx_source,
            }),
    };
  };
}

function provenanceLabel(model: string): string {
  if (!model || model === 'template') return 'Rédigé à partir d’un modèle type (sans IA)';
  return `Rédigé par l'IA (${model})`;
}

function StatusBadge({ status }: { status: BoardReport['status'] }) {
  const { t } = useI18n();
  const approved = status === 'approved';
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 text-xs font-medium px-2 py-0.5 rounded-full border',
        approved
          ? 'bg-success/10 text-success-text border-success/30'
          : 'bg-warning/10 text-warning-text border-warning/30',
      )}
    >
      {approved ? <CheckCircle2 size={12} /> : <ScrollText size={12} />}
      {approved ? t('boardReport.status.approved') : t('boardReport.status.draft')}
    </span>
  );
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export const BoardReportPage = () => {
  const { t } = useI18n();
  const { reports, isLoading, error, generate, remove } = useBoardReports();
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [period, setPeriod] = useState('');
  const [locale, setLocale] = useState<BoardLocale>('fr');

  // Auto-select the most recent report once the list loads.
  useEffect(() => {
    if (!selectedId && reports.length > 0) setSelectedId(reports[0].id);
  }, [reports, selectedId]);

  const onGenerate = () => {
    generate.mutate(
      { period_label: period.trim() || undefined, locale },
      { onSuccess: (r) => setSelectedId(r.id) },
    );
    setPeriod('');
  };

  return (
    <PageFrame>
      <PageHeader
        title="Rapport du conseil"
        subtitle="Une synthèse mensuelle, non technique, pour le conseil d'administration : posture de risque, conformité réglementaire et exposition financière dans la devise de l'organisation. Généré en brouillon, relu, puis approuvé avant diffusion."
        actions={
          <>
            <input
              value={period}
              onChange={(e) => setPeriod(e.target.value)}
              aria-label={t('boardReport.generate.period')}
              placeholder={
                locale === 'fr'
                  ? t('boardReport.generate.placeholderFr')
                  : t('boardReport.generate.placeholderEn')
              }
              className="bg-surface border border-border rounded-lg px-3 py-2 text-sm w-48 focus:outline-none focus:ring-2 focus:ring-primary/40"
            />
            <select
              value={locale}
              onChange={(e) => setLocale(e.target.value as BoardLocale)}
              className="bg-surface border border-border rounded-lg px-2 py-2 text-sm focus:outline-none"
              aria-label="Langue"
            >
              <option value="fr">FR</option>
              <option value="en">EN</option>
            </select>
            <Button
              variant="primary"
              icon={FileText}
              onClick={onGenerate}
              loading={generate.isPending}
            >
              Générer
            </Button>
          </>
        }
      />

      {generate.isError && (
        <div className="mb-4 flex items-center gap-2 text-sm text-danger-text bg-danger/10 border border-danger/20 rounded-lg px-4 py-2">
          <AlertTriangle size={16} /> Le rapport n’a pas pu être généré. Réessayez.
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        {/* List */}
        <div
          className={cn(
            'space-y-3',
            !isLoading && !error && reports.length === 0 ? 'lg:col-span-12' : 'lg:col-span-4',
          )}
        >
          {isLoading ? (
            <ListSkeleton />
          ) : error ? (
            <div className="text-sm text-danger-text bg-danger/10 border border-danger/20 rounded-lg p-4">
              Les rapports n’ont pas pu être chargés. Rechargez la page.
            </div>
          ) : reports.length === 0 ? (
            <EmptyList generating={generate.isPending} onGenerate={onGenerate} />
          ) : (
            reports.map((r) => (
              <ReportCard
                key={r.id}
                report={r}
                active={r.id === selectedId}
                onSelect={() => setSelectedId(r.id)}
              />
            ))
          )}
        </div>

        {/* Detail */}
        <div className="lg:col-span-8">
          {selectedId ? (
            <ReportDetail
              key={selectedId}
              id={selectedId}
              onDeleted={() => {
                remove.mutate(selectedId);
                setSelectedId(null);
              }}
              deleting={remove.isPending}
            />
          ) : (
            !isLoading &&
            reports.length > 0 && (
              <div className="text-fg-muted text-sm p-8 text-center">
                Sélectionnez un rapport pour le consulter.
              </div>
            )
          )}
        </div>
      </div>
    </PageFrame>
  );
};

// ---------------------------------------------------------------------------
// List pieces
// ---------------------------------------------------------------------------

function ReportCard({
  report,
  active,
  onSelect,
}: {
  report: BoardReport;
  active: boolean;
  onSelect: () => void;
}) {
  const exposure = useExposure()(report.exposure_snapshot);
  return (
    <button
      onClick={onSelect}
      className={cn(
        'or-card w-full text-left p-4 transition-shadow',
        active ? 'ring-2 ring-accent' : 'hover:ring-1 hover:ring-border-default',
      )}
    >
      <div className="flex items-center justify-between mb-2">
        <span className="font-medium text-sm text-fg-primary truncate">{report.period_label}</span>
        <StatusBadge status={report.status} />
      </div>
      <div className="flex items-center gap-4 text-xs text-fg-secondary">
        <span>
          Conformité{' '}
          <span className="text-fg-primary font-medium">
            {Math.round(report.overall_compliance_percent)}%
          </span>
        </span>
        <span>
          Risques <span className="text-fg-primary font-medium">{report.risks_total}</span>
          {report.risks_critical > 0 && (
            <span className="text-danger-text">
              {' '}
              ({report.risks_critical} critique{report.risks_critical > 1 ? 's' : ''})
            </span>
          )}
        </span>
      </div>
      <div className="mt-1 text-xs text-fg-muted">
        {exposure.value} · {exposure.note}
      </div>
    </button>
  );
}

function ListSkeleton() {
  return (
    <>
      {[0, 1, 2].map((i) => (
        <div key={i} className="or-card p-4">
          <div className="h-4 w-24 bg-surface-1/10 rounded mb-3" />
          <div className="h-3 w-40 bg-surface-1/5 rounded" />
        </div>
      ))}
    </>
  );
}

function EmptyList({ generating, onGenerate }: { generating: boolean; onGenerate: () => void }) {
  // Generating the board report aggregates the real posture + drafts the narrative
  // (LLM when configured) — a genuine multi-second wait, so show the steps (UX-09).
  if (generating) {
    return (
      <div className="or-card p-2">
        <ProgressState
          title="Génération du rapport…"
          stat="À partir des données réelles de votre organisation"
          steps={[
            'Collecte des données (risques, conformité, finances)',
            'Rédaction de la synthèse et des commentaires',
            'Finalisation du brouillon',
          ]}
        />
      </div>
    );
  }
  return (
    <div className="or-card p-8 text-center">
      <FileText size={40} className="mx-auto mb-3 text-fg-muted" />
      <p className="text-sm text-fg-secondary mb-4">
        Aucun rapport pour l'instant. Générez le premier rapport du conseil en un clic.
      </p>
      <Button variant="primary" icon={FileText} onClick={onGenerate} loading={generating}>
        Générer le premier rapport
      </Button>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Detail (edit + approve + download)
// ---------------------------------------------------------------------------

interface Draft {
  executive_summary: string;
  risk_commentary: string;
  compliance_commentary: string;
  financial_commentary: string;
  recommendations: string; // one per line for editing
}

function toDraft(r: BoardReport): Draft {
  return {
    executive_summary: r.executive_summary,
    risk_commentary: r.risk_commentary,
    compliance_commentary: r.compliance_commentary,
    financial_commentary: r.financial_commentary,
    recommendations: (r.recommendations ?? []).join('\n'),
  };
}

function ReportDetail({
  id,
  onDeleted,
  deleting,
}: {
  id: string;
  onDeleted: () => void;
  deleting: boolean;
}) {
  const { t, fmt } = useI18n();
  const { report, isLoading, error, update, approve, download } = useBoardReport(id);
  const toExposure = useExposure();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [confirmingDelete, setConfirmingDelete] = useState(false);
  // Approval freezes the report and puts the approver's name in the PDF, so
  // it is asked, never done on one click (#1876).
  const [confirmingApproval, setConfirmingApproval] = useState(false);

  useEffect(() => {
    if (report) setDraft(toDraft(report));
  }, [report]);

  const dirty = useMemo(() => {
    if (!report || !draft) return false;
    const original = toDraft(report);
    return (Object.keys(original) as (keyof Draft)[]).some((k) => original[k] !== draft[k]);
  }, [report, draft]);

  if (isLoading || !report || !draft) {
    return <div className="or-skeleton h-96 rounded-xl" />;
  }
  if (error) {
    return (
      <div className="text-sm text-danger-text bg-danger/10 border border-danger/20 rounded-lg p-4">
        Ce rapport n’a pas pu être chargé. Rechargez la page.
      </div>
    );
  }

  const exposure = toExposure(report.exposure_snapshot ?? null);
  const readOnly = report.status === 'approved';
  // A draft of the former method quotes amounts nobody entered: the API refuses
  // its approval, and the page says so instead of offering it.
  const formerDraft = !readOnly && !report.exposure_snapshot;

  const onSave = () => {
    update.mutate({
      executive_summary: draft.executive_summary,
      risk_commentary: draft.risk_commentary,
      compliance_commentary: draft.compliance_commentary,
      financial_commentary: draft.financial_commentary,
      recommendations: draft.recommendations
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean),
    });
  };

  const onConfirmApproval = () => {
    approve.mutate(undefined, { onSettled: () => setConfirmingApproval(false) });
  };

  const set = (k: keyof Draft) => (e: React.ChangeEvent<HTMLTextAreaElement>) =>
    setDraft((d) => (d ? { ...d, [k]: e.target.value } : d));

  return (
    <AnimatePresence mode="wait">
      <motion.div
        key={report.id}
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: 1, y: 0 }}
        className="or-card p-6"
      >
        {/* Header */}
        <div className="flex items-start justify-between gap-4 mb-1">
          <div>
            <h3 className="text-lg font-medium text-fg-primary">{report.title}</h3>
            <p className="text-xs text-fg-muted mt-0.5">
              {provenanceLabel(report.generated_by_model)}
            </p>
          </div>
          <StatusBadge status={report.status} />
        </div>

        {/* Posture KPIs */}
        <div className="grid grid-cols-3 gap-3 my-5">
          <KpiTile label="Conformité" value={`${Math.round(report.overall_compliance_percent)}%`} />
          <KpiTile
            label="Risques actifs"
            value={`${report.risks_total}`}
            sub={
              report.risks_critical > 0
                ? `${report.risks_critical} critique${report.risks_critical > 1 ? 's' : ''}`
                : 'aucun critique'
            }
            danger={report.risks_critical > 0}
          />
          <KpiTile
            label={t('boardReport.exposure.label')}
            value={exposure.value}
            sub={exposure.note}
            small
          />
        </div>

        {exposure.detail && (
          <p className="-mt-3 mb-5 text-xs text-fg-muted" data-testid="board-exposure-detail">
            {exposure.detail}
          </p>
        )}

        <RiskChips report={report} />

        {/* Narrative */}
        <div className="mt-5 space-y-4">
          <Section
            title="Synthèse exécutive"
            value={draft.executive_summary}
            onChange={set('executive_summary')}
            readOnly={readOnly}
            rows={5}
          />
          <Section
            title="Posture de risque"
            value={draft.risk_commentary}
            onChange={set('risk_commentary')}
            readOnly={readOnly}
          />
          <Section
            title="Conformité réglementaire"
            value={draft.compliance_commentary}
            onChange={set('compliance_commentary')}
            readOnly={readOnly}
          />
          <Section
            title="Exposition financière"
            value={draft.financial_commentary}
            onChange={set('financial_commentary')}
            readOnly={readOnly}
          />
          <Section
            title="Recommandations (une par ligne)"
            value={draft.recommendations}
            onChange={set('recommendations')}
            readOnly={readOnly}
            rows={4}
          />

          {report.frameworks_snapshot && report.frameworks_snapshot.length > 0 && (
            <div>
              <h4 className="text-sm font-medium text-fg-secondary mb-2">
                Conformité par référentiel
              </h4>
              <div className="space-y-2">
                {report.frameworks_snapshot.map((f) => (
                  <div key={f.name + f.version} className="flex items-center gap-3">
                    <span className="text-xs text-fg-secondary w-40 truncate">
                      {f.name}
                      {f.version ? ` (${f.version})` : ''}
                    </span>
                    <div className="flex-1 h-2 bg-surface-1/5 rounded-full overflow-hidden">
                      <div
                        className="h-full bg-primary rounded-full"
                        style={{ width: `${Math.min(100, Math.max(0, f.percent_complete))}%` }}
                      />
                    </div>
                    <span className="text-xs text-fg-secondary w-24 text-right">
                      {Math.round(f.percent_complete)}% ({f.implemented}/{f.applicable})
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* Actions */}
        <div className="flex flex-wrap items-center gap-2 mt-6 pt-4 border-t border-border">
          {!readOnly && (
            <>
              <Button
                variant="primary"
                onClick={onSave}
                disabled={!dirty}
                loading={update.isPending}
              >
                Enregistrer les modifications
              </Button>
              <Button
                variant="secondary"
                onClick={() => {
                  approve.reset();
                  setConfirmingApproval(true);
                }}
                loading={approve.isPending}
                disabled={formerDraft}
                aria-describedby={formerDraft ? 'board-former-draft' : undefined}
              >
                <CheckCircle2 size={16} className="mr-2" /> {t('boardReport.approve.action')}
              </Button>
            </>
          )}
          <Button variant="ghost" onClick={() => download.mutate()} loading={download.isPending}>
            <Download size={16} className="mr-2" /> Télécharger le PDF
          </Button>
          <div className="flex-1" />
          <Button
            variant="destructive"
            onClick={() => setConfirmingDelete(true)}
            loading={deleting}
            title={t('common.delete')}
            aria-label={t('common.delete')}
          >
            <Trash2 size={16} />
          </Button>
        </div>

        {formerDraft && (
          <p id="board-former-draft" className="mt-3 text-sm text-fg-muted">
            {t('boardReport.exposure.oldMethodApproval')}
          </p>
        )}
        {approve.isError && (
          <p
            role="alert"
            className="mt-3 flex items-center gap-2 text-sm text-danger-text bg-danger/10 border border-danger/20 rounded-lg px-4 py-2"
          >
            <AlertTriangle size={16} /> {t('boardReport.approve.error')}
          </p>
        )}

        {readOnly && (
          <p className="text-xs text-fg-muted mt-3">
            {t('boardReport.approved.frozen')}
            {report.approved_at &&
              ' ' +
                (report.approved_by_name
                  ? t('boardReport.approved.by', {
                      name: report.approved_by_name,
                      date: fmt.date(report.approved_at),
                    })
                  : t('boardReport.approved.on', { date: fmt.date(report.approved_at) }))}
          </p>
        )}

        <AlertDialog
          open={confirmingDelete}
          tone="destructive"
          onCancel={() => setConfirmingDelete(false)}
          onConfirm={onDeleted}
          title={t('boardReport.remove.title')}
          description={t('boardReport.remove.body')}
          confirmLabel={t('common.delete')}
          cancelLabel={t('common.cancel')}
          busy={deleting}
        />
        <AlertDialog
          open={confirmingApproval}
          onCancel={() => setConfirmingApproval(false)}
          onConfirm={onConfirmApproval}
          title={t('boardReport.approve.confirmTitle')}
          description={t('boardReport.approve.confirmBody')}
          confirmLabel={t('boardReport.approve.confirm')}
          cancelLabel={t('boardReport.approve.cancel')}
          busy={approve.isPending}
        >
          {report.period_label && (
            <p className="text-sm font-medium text-fg-primary">
              {t('boardReport.approve.period', { period: report.period_label })}
            </p>
          )}
        </AlertDialog>
      </motion.div>
    </AnimatePresence>
  );
}

function KpiTile({
  label,
  value,
  sub,
  danger,
  small,
}: {
  label: string;
  value: string;
  sub?: string;
  danger?: boolean;
  small?: boolean;
}) {
  return (
    <div className="bg-surface-1/5 border border-border rounded-lg p-3">
      <div className="text-[11px] text-fg-muted mb-1">{label}</div>
      <div
        className={cn(
          'font-medium',
          small ? 'text-base' : 'text-2xl',
          danger && 'text-danger-text',
        )}
      >
        {value}
      </div>
      {sub && <div className="text-[11px] text-fg-muted mt-0.5">{sub}</div>}
    </div>
  );
}

function RiskChips({ report }: { report: BoardReport }) {
  const chips = [
    { label: 'Critiques', count: report.risks_critical, color: 'bg-danger' },
    { label: 'Élevés', count: report.risks_high, color: 'bg-warning' },
    { label: 'Moyens', count: report.risks_medium, color: 'bg-warning' },
    { label: 'Faibles', count: report.risks_low, color: 'bg-success' },
  ];
  return (
    <div className="flex flex-wrap gap-3">
      {chips.map((c) => (
        <span key={c.label} className="inline-flex items-center gap-1.5 text-xs text-fg-secondary">
          <span className={cn('w-2.5 h-2.5 rounded-sm', c.color)} />
          {c.label}: <span className="font-medium">{c.count}</span>
        </span>
      ))}
    </div>
  );
}

function Section({
  title,
  value,
  onChange,
  readOnly,
  rows = 3,
}: {
  title: string;
  value: string;
  onChange: (e: React.ChangeEvent<HTMLTextAreaElement>) => void;
  readOnly: boolean;
  rows?: number;
}) {
  const titleId = useId();
  return (
    <div>
      <div className="flex items-center gap-2 mb-1.5">
        {title === 'Posture de risque' ? (
          <ShieldAlert size={14} className="text-fg-muted" />
        ) : (
          <FileText size={14} className="text-fg-muted" />
        )}
        <h4 id={titleId} className="text-sm font-medium text-fg-secondary">
          {title}
        </h4>
      </div>
      {readOnly ? (
        <p className="text-sm text-fg-secondary whitespace-pre-wrap leading-relaxed">
          {value || '—'}
        </p>
      ) : (
        <textarea
          aria-labelledby={titleId}
          value={value}
          onChange={onChange}
          rows={rows}
          className="w-full bg-surface-1/5 border border-border rounded-lg p-3 text-sm text-fg-primary leading-relaxed resize-y focus:outline-none focus:ring-2 focus:ring-primary/40"
        />
      )}
    </div>
  );
}

export default BoardReportPage;
