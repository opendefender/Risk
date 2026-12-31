// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// OR26-03 — in-app MFA enrolment.
//
// Before this, the only way to turn MFA on was the mandated path inside the
// login screen: you could not enrol voluntarily, which made "enrol before your
// deadline" advice with no button attached. This dialog is the button — the
// same two server calls (setup, then verify), reachable from the banner and
// from Settings → Security.

import { useEffect, useRef, useState } from 'react';
import { OtpField, cn, Modal, Button } from '../../shared/ds';
import { Loader2, Copy, Check } from 'lucide-react';
import { toast } from 'sonner';

import { setupMFA, verifyMFA, type MFASetupResult } from './authService';
import { useInvalidateMFAStatus } from './useMfa';
import { useUIStore } from '../../store/uiStore';

type Phase = 'loading' | 'scan' | 'error';

export function MFAEnrollmentDialog({
  onClose,
  onEnrolled,
}: {
  onClose: () => void;
  onEnrolled?: () => void;
}) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const invalidateStatus = useInvalidateMFAStatus();

  const [phase, setPhase] = useState<Phase>('loading');
  const [setup, setSetup] = useState<MFASetupResult | null>(null);
  const [code, setCode] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [copied, setCopied] = useState(false);
  // Each POST /auth/mfa/setup issues a new key and voids the previous one
  // (#714). React runs effects twice in development, so without this guard a
  // second call could leave on screen a QR code the server no longer accepts.
  // Tracked outside render so a re-render cannot repeat it.
  const requested = useRef(false);

  useEffect(() => {
    if (requested.current) return;
    requested.current = true;
    setupMFA()
      .then((r) => {
        setSetup(r);
        setPhase('scan');
      })
      .catch(() => {
        requested.current = false;
        setPhase('error');
      });
  }, []);

  // `codeOverride`: onComplete below fires synchronously inside the same
  // commit as the `setCode` it follows, before React applies that update —
  // reading the `code` closure here would still see the PREVIOUS value.
  // Passing the just-completed value directly sidesteps the stale read.
  const submit = async (e?: React.FormEvent, codeOverride?: string) => {
    e?.preventDefault();
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      await verifyMFA((codeOverride ?? code).trim());
      await invalidateStatus();
      toast.success(
        tr('Authentification à deux facteurs activée', 'Two-factor authentication enabled'),
      );
      onEnrolled?.();
      onClose();
    } catch {
      setError(
        tr(
          'Code invalide. Vérifiez l’heure de votre appareil et réessayez.',
          'Invalid code. Check your device clock and try again.',
        ),
      );
    } finally {
      setBusy(false);
    }
  };

  const qrSrc = setup?.qr_code
    ? setup.qr_code.startsWith('data:')
      ? setup.qr_code
      : `data:image/jpeg;base64,${setup.qr_code}`
    : '';

  const copySecret = async () => {
    if (!setup?.secret) return;
    try {
      await navigator.clipboard.writeText(setup.secret);
      setCopied(true);
      // The icon swap alone does not tell a screen-reader user anything
      // happened — the toast is the announcement, same live region every
      // other confirmation in the product uses.
      toast.success(tr('Clé copiée', 'Key copied'));
      setTimeout(() => setCopied(false), 2000);
    } catch {
      toast.error(
        tr(
          'La clé n’a pas pu être copiée. Sélectionnez-la et copiez-la à la main.',
          'Could not copy the key. Select it and copy it by hand.',
        ),
      );
    }
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={tr('Activer le MFA', 'Enable MFA')}
      closeLabel={tr('Fermer', 'Close')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {tr('Plus tard', 'Later')}
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="mfa-enrol"
            loading={busy}
            disabled={phase !== 'scan' || code.trim().length < 6}
          >
            {tr('Activer', 'Enable')}
          </Button>
        </>
      }
    >
      <form id="mfa-enrol" onSubmit={submit} className="flex flex-col gap-4">
        {phase === 'loading' && (
          <div className="flex items-center gap-2 text-[13px] text-ink-soft" role="status">
            <Loader2 size={16} className="animate-spin" />
            {tr('Préparation de l’activation…', 'Preparing the setup…')}
          </div>
        )}

        {phase === 'error' && (
          <div className="text-[13px]" style={{ color: 'var(--critical)' }} role="alert">
            {tr(
              "L'activation du MFA n'a pas pu démarrer. Réessayez, ou contactez un administrateur si le problème persiste.",
              'Could not start MFA setup. Try again, or contact an administrator if this persists.',
            )}
          </div>
        )}

        {phase === 'scan' && setup && (
          <>
            <p className="text-[13px] text-ink-soft leading-relaxed">
              {tr(
                'Scannez ce QR code avec votre application d’authentification, puis saisissez le code à 6 chiffres qu’elle affiche.',
                'Scan this QR code with your authenticator app, then enter the 6-digit code it shows.',
              )}
            </p>

            {qrSrc && (
              <div
                className="flex justify-center p-3 rounded-[13px]"
                // A QR code needs a white quiet zone in BOTH themes or phone
                // scanners miss it: a scanner requirement, not a theme colour.
                // eslint-disable-next-line openrisk/no-raw-colors -- QR quiet zone
                style={{ background: '#fff' }}
              >
                <img
                  src={qrSrc}
                  alt={tr('QR code d’activation MFA', 'MFA enrollment QR code')}
                  width={168}
                  height={168}
                />
              </div>
            )}

            <div className="flex items-center gap-2">
              <code
                className="flex-1 text-[12px] px-3 py-2 rounded-[9px] text-ink break-all"
                style={{ background: 'var(--bg-elevated)', border: '1px solid var(--border)' }}
              >
                {setup.secret}
              </code>
              <button
                type="button"
                onClick={copySecret}
                className="h-9 w-9 rounded-full grid place-items-center text-ink-soft hover:text-ink transition-colors shrink-0"
                style={{ background: 'var(--bg-hover)' }}
                /* The accessible name follows the state, the same way the
                     icon does — the icon alone is silent to a screen reader. */
                aria-label={copied ? tr('Copié', 'Copied') : tr('Copier la clé', 'Copy the key')}
              >
                {/* Both icons stacked in one grid cell and cross-faded, not
                      swapped outright — no rotation, no pop, just opacity and
                      a slight scale on --motion-hover. */}
                <span className="grid">
                  <Copy
                    aria-hidden="true"
                    size={16}
                    className={cn(
                      '[grid-area:1/1] transition-[opacity,transform] duration-fast ease-out',
                      copied ? 'opacity-0 scale-75' : 'opacity-100 scale-100',
                    )}
                  />
                  <Check
                    aria-hidden="true"
                    size={16}
                    className={cn(
                      '[grid-area:1/1] transition-[opacity,transform] duration-fast ease-out',
                      copied ? 'opacity-100 scale-100' : 'opacity-0 scale-75',
                    )}
                  />
                </span>
              </button>
            </div>

            {setup.backup_codes?.length > 0 && (
              <div>
                <div className="text-xs text-ink-muted mb-1.5">
                  {tr('Codes de secours', 'Backup codes')}
                </div>
                <p className="text-[12px] text-ink-soft mb-2 leading-relaxed">
                  {tr(
                    'Conservez-les hors ligne. Chacun ne fonctionne qu’une fois, et ils sont votre seule issue si vous perdez votre appareil.',
                    'Keep these offline. Each works once, and they are your only way back in if you lose your device.',
                  )}
                </p>
                <div className="grid grid-cols-2 gap-1.5">
                  {setup.backup_codes.map((c) => (
                    <code
                      key={c}
                      className="text-[12px] px-2 py-1.5 rounded-[8px] text-ink text-center"
                      style={{
                        background: 'var(--bg-elevated)',
                        border: '1px solid var(--border)',
                      }}
                    >
                      {c}
                    </code>
                  ))}
                </div>
              </div>
            )}

            {/* A plain div, not a wrapping <label>: OtpField labels itself
                  via the `label` prop (the exact case its doc comment names
                  this dialog for), so there is one accessible name rather than
                  an implicit association that would be fragile to a future
                  refactor un-nesting the input. */}
            <div className="flex flex-col gap-1.5">
              <span className="text-xs text-ink-muted">
                {tr('Code à 6 chiffres', '6-digit code')}
              </span>
              <OtpField
                label={tr('Code à 6 chiffres', '6-digit code')}
                value={code}
                onValueChange={(next) => {
                  setCode(next);
                  setError('');
                }}
                onComplete={(value) => {
                  if (!busy) void submit(undefined, value);
                }}
                length={6}
                invalid={!!error}
                describedBy={error ? 'mfa-enrol-error' : undefined}
              />
            </div>

            {error && (
              <div
                id="mfa-enrol-error"
                role="alert"
                className="text-[12.5px]"
                style={{ color: 'var(--critical)' }}
              >
                {error}
              </div>
            )}
          </>
        )}
      </form>
    </Modal>
  );
}
