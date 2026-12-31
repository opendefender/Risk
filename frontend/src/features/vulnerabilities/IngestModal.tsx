// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Import findings from a named integration: pick the source, paste the tool's
// native findings JSON (an array of objects, exactly as exported), submit. The
// backend normalises + risk-based prioritises + upserts them.

import { Modal, Button } from '../../shared/ds';
import { useState } from 'react';
import { toast } from 'sonner';
import { useUIStore } from '../../store/uiStore';
import { useVulnMutations } from './useVulnerabilities';
import type { VulnSource } from './vulnerabilityService';
import { SOURCE_LABEL } from './vulnMeta';

const SOURCES: VulnSource[] = [
  'nessus',
  'openvas',
  'qualys',
  'ms_defender',
  'aws_inspector',
  'azure_defender',
  'crowdstrike',
  'manual',
];

// One JSON snippet per source documenting the native payload shape that source
// emits, so the user pasting an export knows what is expected. This is format
// documentation for an input field, not tenant data: nothing here is ever
// rendered as if it were a vulnerability the tenant has.
const FORMAT_EXAMPLES: Record<string, string> = {
  nessus: `[{ "plugin_id": "156032", "plugin_name": "Apache Log4j RCE", "cvss3_base_score": 9.8, "cve": "CVE-2021-44228", "severity": 4, "host": "web-01", "solution": "Upgrade log4j" }]`,
  crowdstrike: `[{ "id": "cs-1", "cve": { "id": "CVE-2023-23397", "base_score": 9.1, "severity": "CRITICAL", "exploit_status": 90 }, "host_info": { "hostname": "pc-42" } }]`,
  manual: `[{ "title": "SMB legacy", "cve": "CVE-2017-0144", "cvss": 5.0, "kev": true, "host": "web-01" }]`,
};

export function IngestModal({ isOpen, onClose }: { isOpen: boolean; onClose: () => void }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { ingest } = useVulnMutations();
  const [source, setSource] = useState<VulnSource>('nessus');
  const [raw, setRaw] = useState('');

  if (!isOpen) return null;

  const submit = async () => {
    let findings: Record<string, unknown>[];
    try {
      const parsed = JSON.parse(raw);
      findings = Array.isArray(parsed) ? parsed : [parsed];
    } catch {
      toast.error(
        tr(
          'Ce texte n’est pas du JSON valide. Collez le tableau exporté par l’outil.',
          'This is not valid JSON. Paste the array exported by the tool.',
        ),
      );
      return;
    }
    if (findings.length === 0) {
      toast.error(tr('Le tableau ne contient aucun constat.', 'The array holds no findings.'));
      return;
    }
    try {
      const res = await ingest.mutateAsync({ source, findings });
      toast.success(
        tr(
          `${res.created} créées · ${res.updated} mises à jour`,
          `${res.created} created · ${res.updated} updated`,
        ),
      );
      setRaw('');
      onClose();
    } catch {
      toast.error(
        tr(
          'Les constats n’ont pas pu être importés. Votre texte est conservé. Réessayez.',
          'The findings could not be imported. Your text is still here. Try again.',
        ),
      );
    }
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={tr('Importer des constats', 'Import findings')}
      closeLabel={tr('Fermer', 'Close')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {tr('Annuler', 'Cancel')}
          </Button>
          <Button
            variant="primary"
            onClick={submit}
            disabled={!raw.trim()}
            loading={ingest.isPending}
          >
            {tr('Importer', 'Import')}
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <div>
          <div className="text-[11px] font-medium text-ink-muted mb-1.5">
            {tr('Source', 'Source')}
          </div>
          <div className="flex flex-wrap gap-2">
            {SOURCES.map((s) => (
              <button
                key={s}
                onClick={() => setSource(s)}
                className="h-8 px-3 rounded-full text-[12.5px] font-medium"
                style={{
                  border: `1px solid ${source === s ? 'var(--accent)' : 'var(--border-strong)'}`,
                  color: source === s ? 'var(--accent)' : 'var(--fg-secondary)',
                  background: source === s ? 'var(--accent-soft)' : 'transparent',
                }}
              >
                {SOURCE_LABEL[s]}
              </button>
            ))}
          </div>
        </div>

        <div>
          <div className="flex items-center justify-between mb-1.5">
            <div className="text-[11px] font-medium text-ink-muted">
              {tr('Constats (tableau JSON exporté)', 'Findings (exported JSON array)')}
            </div>
            {FORMAT_EXAMPLES[source] && (
              <button
                onClick={() => setRaw(FORMAT_EXAMPLES[source])}
                className="text-[11.5px] font-medium"
                style={{ color: 'var(--accent-500)' }}
              >
                {tr('Insérer un exemple', 'Insert sample')}
              </button>
            )}
          </div>
          <textarea
            value={raw}
            onChange={(e) => setRaw(e.target.value)}
            rows={10}
            spellCheck={false}
            placeholder={FORMAT_EXAMPLES[source] ?? '[ { ... } ]'}
            className="w-full rounded-[10px] px-3 py-2.5 text-[12.5px] mono text-ink outline-none"
            style={{ background: 'var(--bg-primary)', border: '1px solid var(--border)' }}
          />
          <div className="text-[11px] text-ink-muted mt-1.5">
            {tr(
              'Collez le tableau des constats exporté par l’outil. La normalisation et la priorisation sont automatiques.',
              'Paste the array of findings exported by the tool. Normalisation and prioritisation are automatic.',
            )}
          </div>
        </div>
      </div>
    </Modal>
  );
}
