// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The product tour (spec §8): three coach marks, non-blocking, replayable.
//
// "Non-blocking" is a design constraint with teeth, and it is why this is not a
// modal with a dimmed backdrop:
//   • no overlay intercepts clicks — the app stays fully usable underneath;
//   • Escape, "Skip" and clicking anywhere else all dismiss it;
//   • it points AT things (anchored to a real element) instead of describing them.
//
// Closing is total (#1844): the cross, "Skip", Escape, a press anywhere outside
// the card and a route change all end the whole tour, never just one step — a
// coach mark that outlives the page it was opened on sits on top of the next
// page's content.
//
// It shows once per user and is replayable from the Help menu, which dispatches
// `openrisk:tour`. The "seen" flag is the one piece of purely cosmetic client
// state left in this feature — deliberately: unlike activation, nothing depends
// on it being right, and replaying a tour on a second device is harmless.

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useLocation } from 'react-router';
import { X, ArrowRight } from 'lucide-react';

import { useUIStore } from '../../store/uiStore';

const SEEN_KEY = 'openrisk_tour_seen_v1';

interface CoachMark {
  /** CSS selector of the element to point at. */
  anchor: string;
  fr: { title: string; body: string };
  en: { title: string; body: string };
  placement: 'right' | 'bottom';
}

const MARKS: CoachMark[] = [
  {
    anchor: '[data-tour="new-risk"]',
    placement: 'right',
    fr: {
      title: 'Commencez ici',
      body: "Ajoutez un risque : son score et son exposition financière sont calculés immédiatement. C'est le cœur d'OpenDefender Risk.",
    },
    en: {
      title: 'Start here',
      body: 'Add a risk: its score and financial exposure are computed immediately. This is the heart of OpenDefender Risk.',
    },
  },
  {
    anchor: '[data-tour="search"]',
    placement: 'bottom',
    fr: {
      title: 'Tout retrouver',
      body: 'Risques, actifs, vulnérabilités, contrôles, CVE — une seule recherche. Raccourci : ⌘K (ou « / »).',
    },
    en: {
      title: 'Find anything',
      body: 'Risks, assets, vulnerabilities, controls, CVEs — one search. Shortcut: ⌘K (or “/”).',
    },
  },
  {
    anchor: '[data-tour="nav-compliance"]',
    placement: 'right',
    fr: {
      title: 'Prouver la conformité',
      body: 'Importez un référentiel (ISO 27001, COBAC, BCEAO…) et vos écarts apparaissent, prêts à être remédiés.',
    },
    en: {
      title: 'Prove compliance',
      body: 'Import a framework (ISO 27001, COBAC, BCEAO…) and your gaps appear, ready to be remediated.',
    },
  },
];

function hasSeen(): boolean {
  try {
    return localStorage.getItem(SEEN_KEY) === '1';
  } catch {
    return true; // storage blocked → do not nag
  }
}

function markSeen() {
  try {
    localStorage.setItem(SEEN_KEY, '1');
  } catch {
    /* ignore quota */
  }
}

export function ProductTour() {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const [step, setStep] = useState<number | null>(null);
  // The measurement is tagged with the step it belongs to. Before the layout
  // effect has measured the current step, there is no rect yet — and that is
  // not the same thing as a missing anchor. Reading the two as one skipped the
  // first coach mark on every start, so the tour always opened at 2/3 (#1844).
  const [measured, setMeasured] = useState<{ step: number; rect: DOMRect | null } | null>(null);
  const cardRef = useRef<HTMLDivElement>(null);
  const { pathname } = useLocation();

  // Every close and every start drops the measurement: a stale `{step: 0,
  // rect: null}` from an earlier run would otherwise skip step 1 of a replay.
  const close = useCallback(() => {
    setStep(null);
    setMeasured(null);
    markSeen();
  }, []);

  // Seen as soon as it is shown, not only once closed: a reload or a new tab in
  // the middle of the tour must not relight it on the next page.
  useEffect(() => {
    if (step !== null) markSeen();
  }, [step]);

  // A route change ends the tour. Adjusted during render (React's pattern for
  // state derived from a changing input), not in an effect, so the card is
  // never painted over the new page even for one frame.
  const [tourPath, setTourPath] = useState(pathname);
  if (tourPath !== pathname) {
    setTourPath(pathname);
    if (step !== null) setStep(null);
    if (measured !== null) setMeasured(null);
  }

  // Replay from the Help menu.
  useEffect(() => {
    const replay = () => {
      setMeasured(null);
      setStep(0);
    };
    window.addEventListener('openrisk:tour', replay);
    return () => window.removeEventListener('openrisk:tour', replay);
  }, []);

  // First run: only once the anchors exist, and never for someone who has seen
  // it. Deferred a beat so the shell has painted.
  useEffect(() => {
    if (hasSeen()) return;
    const timer = window.setTimeout(() => {
      // Any anchor, not the first: a read-only member has no "new risk"
      // button (#739) and still benefits from the rest; a missing mark is
      // skipped below.
      if (MARKS.some((m) => document.querySelector(m.anchor))) setStep(0);
    }, 900);
    return () => window.clearTimeout(timer);
  }, []);

  const mark = step === null ? null : MARKS[step];

  // Position against the live anchor, and keep up with scroll/resize.
  useLayoutEffect(() => {
    // Nothing to reset when closed: a stale measurement is ignored below
    // because it is tagged with another step.
    if (!mark || step === null) return;
    const measure = () => {
      const el = document.querySelector(mark.anchor);
      setMeasured({ step, rect: el ? el.getBoundingClientRect() : null });
    };
    measure();
    window.addEventListener('resize', measure);
    window.addEventListener('scroll', measure, true);
    // A banner that arrives late (an address to confirm, #1869) pushes the
    // header down and takes the height from <main>.
    const main = document.querySelector('main');
    const observer = main && 'ResizeObserver' in window ? new ResizeObserver(measure) : null;
    if (main) observer?.observe(main);
    return () => {
      observer?.disconnect();
      window.removeEventListener('resize', measure);
      window.removeEventListener('scroll', measure, true);
    };
  }, [mark, step]);

  useEffect(() => {
    if (step === null) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') close();
    };
    // A press anywhere outside the card dismisses, as the contract above says.
    // The layer under the card is pointer-events-none, so the press still
    // reaches the app: dismissing never swallows the user's click.
    const onPointerDown = (e: PointerEvent) => {
      const card = cardRef.current;
      if (card && e.target instanceof Node && card.contains(e.target)) return;
      close();
    };
    document.addEventListener('keydown', onKey);
    document.addEventListener('pointerdown', onPointerDown, true);
    return () => {
      document.removeEventListener('keydown', onKey);
      document.removeEventListener('pointerdown', onPointerDown, true);
    };
  }, [step, close]);

  if (!mark || step === null) return null;

  // Not measured yet for this step: wait for the layout effect, do not skip.
  if (!measured || measured.step !== step) return null;
  const { rect } = measured;

  // A missing anchor (a route without that element, a permission-hidden nav
  // item) skips forward rather than pointing at nothing.
  if (!rect) {
    if (step < MARKS.length - 1) {
      queueMicrotask(() => setStep(step + 1));
    } else {
      queueMicrotask(close);
    }
    return null;
  }

  const copy = lang === 'fr' ? mark.fr : mark.en;
  const isLast = step === MARKS.length - 1;

  const style: React.CSSProperties =
    mark.placement === 'right'
      ? { top: Math.max(12, rect.top - 8), left: rect.right + 12 }
      : { top: rect.bottom + 12, left: Math.max(12, rect.left - 60) };

  return (
    // No backdrop: the app must stay clickable. `pointer-events-none` on the
    // layer, re-enabled on the card only.
    <div className="fixed inset-0 z-70 pointer-events-none" data-testid="product-tour">
      {/* A ring around the anchor, so the words point at something. */}
      <div
        className="absolute rounded-[10px]"
        style={{
          top: rect.top - 4,
          left: rect.left - 4,
          width: rect.width + 8,
          height: rect.height + 8,
          border: '2px solid var(--accent)',
          transition: ['top', 'left', 'width', 'height']
            .map((p) => `${p} var(--dur-slow) var(--ease-out)`)
            .join(', '),
        }}
      />

      <div
        ref={cardRef}
        role="dialog"
        aria-label={copy.title}
        className="absolute w-[290px] max-w-[86vw] rounded-[14px] p-4 pointer-events-auto"
        style={{
          ...style,
          background: 'var(--bg-elevated)',
          border: '1px solid var(--border-strong)',
          boxShadow: 'var(--elev-3)',
          animation: 'or-scalein var(--motion-enter)',
        }}
      >
        <div className="flex items-start justify-between gap-2 mb-1.5">
          <span className="text-[13.5px] font-medium text-ink">{copy.title}</span>
          <button
            type="button"
            onClick={close}
            className="text-ink-muted hover:text-ink transition-colors"
            aria-label={tr('Fermer', 'Close')}
          >
            <X size={15} />
          </button>
        </div>

        <p className="text-[12.5px] text-ink-soft leading-snug mb-3">{copy.body}</p>

        <div className="flex items-center justify-between gap-3">
          <span className="mono text-[11px] text-ink-muted">
            {step + 1}/{MARKS.length}
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              data-testid="tour-skip"
              onClick={close}
              className="text-[12px] font-medium text-ink-soft"
            >
              {tr('Passer', 'Skip')}
            </button>
            <button
              type="button"
              data-testid="tour-next"
              onClick={() => (isLast ? close() : setStep((s) => (s ?? 0) + 1))}
              className="h-8 px-3 rounded-full text-[12px] font-medium inline-flex items-center gap-1.5"
              style={{
                background: 'var(--accent-solid)',
                color: 'var(--fg-on-solid)',
              }}
            >
              {isLast ? tr('Terminer', 'Done') : tr('Suivant', 'Next')}
              {!isLast && <ArrowRight size={13} />}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
