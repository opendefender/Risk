// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// OR26-03 step 3 — re-propose MFA once the user has seen the value.
//
// The whole point of deferring enrolment is that "secure your account" lands
// badly before someone knows what the account is for. Once they have reached the
// Aha moment — a cyber score computed on their own data with a real compliance
// gap identified — the same ask is a reasonable one, and this is where it goes.
//
// THE TRIGGER IS THE SERVER'S, NOT OURS. It reads activation.aha_reached_at,
// which the executive dashboard use case records once per tenant from real data.
// Nothing here sets or simulates that flag: a prompt that fires because the
// client decided the moment had arrived would be a prompt that fires at the
// wrong time for every user who took a different path through the product.

import { Modal, Button } from '../../shared/ds';
import { useEffect, useState } from 'react';

import { useMFAStatus } from './useMfa';
import { MFAEnrollmentDialog } from './MFAEnrollmentDialog';
import { useActivationState } from '../onboarding/useActivation';
import { useUIStore } from '../../store/uiStore';

/**
 * Cooldown so the same ask does not reappear on every navigation.
 *
 * Twenty-four hours: long enough that declining is respected for the rest of the
 * working day, short enough that a member who genuinely means to enrol is
 * reminded tomorrow. Cosmetic only — it gates a prompt, never an obligation, and
 * a privileged account's deadline runs regardless of what is stored here.
 */
const COOLDOWN_KEY = 'openrisk_mfa_post_aha_prompt_at';
const COOLDOWN_MS = 24 * 60 * 60 * 1000;

function withinCooldown(now = Date.now()): boolean {
  const raw = localStorage.getItem(COOLDOWN_KEY);
  if (!raw) return false;
  const at = Number(raw);
  return Number.isFinite(at) && now - at < COOLDOWN_MS;
}

export function MFAPostAhaPrompt() {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);

  const { data: status } = useMFAStatus();
  const { data: activation } = useActivationState();

  const [open, setOpen] = useState(false);
  const [enrolling, setEnrolling] = useState(false);

  const ahaReached = !!activation?.aha_reached_at;
  const notConfigured = !!status && status.state !== 'configured';
  // Deliberately silent once enrolment is mandatory: the banner is already an
  // alert and the server is already refusing requests. A modal on top of that
  // is noise stacked on a blocker, not urgency.
  const alreadyBlocked = status?.state === 'required';
  const eligible = ahaReached && notConfigured && !alreadyBlocked;

  // Decided while rendering, not in an effect (#878): the prompt opens on the
  // render where the user becomes eligible, without a second render pass. The
  // decision is taken once per transition into eligibility, as the effect did.
  const [wasEligible, setWasEligible] = useState(false);
  if (eligible !== wasEligible) {
    setWasEligible(eligible);
    if (eligible && !withinCooldown()) setOpen(true);
  }

  // Starting the cooldown is the side effect, and it stays in an effect.
  useEffect(() => {
    if (open) localStorage.setItem(COOLDOWN_KEY, String(Date.now()));
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open]);

  if (enrolling) {
    return (
      <MFAEnrollmentDialog onClose={() => setEnrolling(false)} onEnrolled={() => setOpen(false)} />
    );
  }
  return (
    <Modal
      open={open}
      onClose={() => setOpen(false)}
      title={tr('Protégez ce que vous venez de construire', 'Protect what you just built')}
      closeLabel={tr('Fermer', 'Close')}
      footer={
        <>
          <Button variant="secondary" onClick={() => setOpen(false)}>
            {tr('Plus tard', 'Later')}
          </Button>
          <Button variant="primary" onClick={() => setEnrolling(true)}>
            {tr('Activer le MFA', 'Enable MFA')}
          </Button>
        </>
      }
    >
      <p
        data-testid="mfa-post-aha-prompt"
        className="m-0 text-[13px] leading-relaxed text-ink-soft"
      >
        {tr(
          'Votre registre de risques et votre posture de conformité vivent désormais dans OpenDefender Risk. L’authentification à deux facteurs empêche qu’un mot de passe compromis suffise à y accéder — deux minutes suffisent.',
          'Your risk register and compliance posture now live in OpenDefender Risk. Two-factor authentication stops a leaked password from being enough to reach them — it takes two minutes.',
        )}
      </p>
    </Modal>
  );
}
