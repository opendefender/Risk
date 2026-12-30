// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial

import { useId, useState } from 'react';
import { Button, Field, Input, Modal } from '../../shared/ds';
import { useUIStore } from '../../store/uiStore';

/**
 * Suspending a rule demands a reason: the next person needs to know why before
 * switching it back on.
 */
export function SuspendRuleDialog({
  name,
  busy,
  onClose,
  onSuspend,
}: {
  name: string;
  busy: boolean;
  onClose: () => void;
  onSuspend: (reason: string) => void;
}) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const formId = useId();
  const [reason, setReason] = useState('');

  return (
    <Modal
      open
      onClose={onClose}
      dismissable={!busy}
      title={tr('Suspendre cette règle ?', 'Suspend this rule?')}
      subtitle={name}
      closeLabel={tr('Fermer', 'Close')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            {tr('Annuler', 'Cancel')}
          </Button>
          <Button
            variant="primary"
            type="submit"
            form={formId}
            loading={busy}
            disabled={!reason.trim()}
          >
            {tr('Suspendre', 'Suspend')}
          </Button>
        </>
      }
    >
      <form
        id={formId}
        onSubmit={(e) => {
          e.preventDefault();
          if (reason.trim()) onSuspend(reason.trim());
        }}
      >
        <Field
          label={tr('Pourquoi la suspendre ?', 'Why suspend it?')}
          description={tr('Visible par toute l’équipe.', 'Visible to the whole team.')}
        >
          <Input value={reason} onChange={(e) => setReason(e.target.value)} autoFocus />
        </Field>
      </form>
    </Modal>
  );
}
