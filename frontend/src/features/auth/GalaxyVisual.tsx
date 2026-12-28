// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The backdrop of the auth screens' narrative panel (#1887): the galaxy, and the
// gradient that carries it into the form panel.
//
// It is decoration. Without WebGL, or if the context is lost, it falls back to
// the plain orbit; nothing about signing in depends on it.

import { useEffect, useRef, useState, type RefObject } from 'react';

import { startGalaxy } from './galaxyScene';

/** Nodes on the orbit. Colours are the severity ramp, matching the risk registers. */
const ORBIT_NODES: { color: string; angle: number; radius: number; period: number }[] = [
  { color: 'var(--critical)', angle: 20, radius: 118, period: 26 },
  { color: 'var(--high)', angle: 95, radius: 92, period: 22 },
  { color: 'var(--medium)', angle: 168, radius: 124, period: 30 },
  { color: 'var(--low)', angle: 246, radius: 78, period: 18 },
  { color: 'var(--accent-2)', angle: 310, radius: 110, period: 24 },
];

/**
 * The fallback when WebGL is missing: concentric rings with nodes on them.
 *
 * Rendered as SVG and animated with CSS rotation on the whole group, so it costs
 * one composited transform rather than five per-node animations. The rotation is
 * slow (18–30 s) and continuous — it reads as ambient rather than as something
 * demanding attention, which is what an animation behind a password field has to
 * be.
 */
function RiskOrbit({ reduced }: { reduced: boolean }) {
  return (
    <svg
      viewBox="-140 -140 280 280"
      className="absolute inset-0 m-auto h-[280px] w-[280px]"
      data-testid="auth-orbit"
      role="presentation"
      aria-hidden="true"
    >
      <defs>
        <radialGradient id="orbit-core">
          <stop offset="0%" stopColor="var(--accent)" stopOpacity="0.95" />
          <stop offset="100%" stopColor="var(--accent-2)" stopOpacity="0.75" />
        </radialGradient>
      </defs>

      {[52, 86, 120].map((r) => (
        // The hero panel is a fixed dark brand surface in BOTH themes (see the
        // backdrop in GalaxyVisual), so a theme-following token would render this
        // ring invisible in light mode. White at 14% is a hairline on that
        // surface, not a themed colour.
        // eslint-disable-next-line openrisk/no-raw-colors -- brand surface, see above
        <circle key={r} r={r} fill="none" stroke="rgba(255,255,255,.14)" strokeWidth="1" />
      ))}

      {/* Sweep line — the radar reference in the logo, made literal. */}
      {!reduced && (
        <g style={{ animation: 'or-orbit 12s linear infinite', transformOrigin: '0 0' }}>
          <line
            x1="0"
            y1="0"
            x2="126"
            y2="0"
            stroke="var(--accent)"
            strokeWidth="1.5"
            opacity="0.5"
          />
        </g>
      )}

      {ORBIT_NODES.map((n, i) => {
        const rad = (n.angle * Math.PI) / 180;
        const cx = Math.cos(rad) * n.radius;
        const cy = Math.sin(rad) * n.radius;
        return (
          <g
            key={i}
            style={
              reduced
                ? undefined
                : {
                    animation: `or-orbit ${n.period}s linear infinite`,
                    transformOrigin: '0 0',
                  }
            }
          >
            <circle cx={cx} cy={cy} r="6" fill={n.color} opacity="0.95" />
            <circle cx={cx} cy={cy} r="12" fill={n.color} opacity="0.18" />
          </g>
        );
      })}

      <circle r="26" fill="url(#orbit-core)" />
    </svg>
  );
}

/**
 * How far the galaxy runs past the panel, under the form's empty margin. It stops
 * 40 px short of the 380 px form column: (55vw - 380px) / 2 - 40px.
 */
const BLEED = 'clamp(24px, 27.5vw - 230px, 260px)';

// Night, then indigo, then the form background: the edge of a planet seen from
// orbit. Both themes share the shape and the stops, and differ only in how they
// leave the indigo. Going straight from night to the form background would pass
// through a dirty grey in light, and show no gradient at all in dark.
/* eslint-disable openrisk/no-raw-colors -- brand surface, see above */
const horizon = (...[a, b, c, d]: [string, string, string, string]) =>
  `radial-gradient(ellipse 100% 110% at 0 47%, #07080f 56%, #0e1233 66%, #1f2566 75%, ${a} 82%, ${b} 88%, ${c} 93%, ${d} 97%, var(--bg-app))`;
const BACKDROP = {
  light: horizon('#4a51a8', '#8d91d6', '#c3c2e8', '#e4e1ec'),
  dark: horizon('#2b3185', '#262b6c', '#1d2047', '#161828'),
} as const;
/* eslint-enable openrisk/no-raw-colors */

/** The canvas is opaque, so it is masked out before the gradient turns light. */
/* eslint-disable openrisk/no-raw-colors -- mask alpha, not a colour */
const FADE =
  'linear-gradient(90deg, black 44%, rgb(0 0 0 / .88) 54%, rgb(0 0 0 / .58) 64%, rgb(0 0 0 / .28) 74%, rgb(0 0 0 / .08) 83%, transparent 91%)';
/* eslint-enable openrisk/no-raw-colors */

interface GalaxyVisualProps {
  /** The panel the galaxy is centred on, and which receives the pointer. */
  panelRef: RefObject<HTMLDivElement | null>;
  reduced: boolean;
  theme: 'light' | 'dark';
}

export function GalaxyVisual({ panelRef, reduced, theme }: GalaxyVisualProps) {
  const skyRef = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const sky = skyRef.current;
    const panel = panelRef.current;
    if (!sky || !panel || failed) return;
    // A canvas per run: teardown releases the WebGL context, and a canvas whose
    // context was released can never get another one.
    const canvas = document.createElement('canvas');
    canvas.className = 'absolute inset-0 block h-full w-full';
    let stop: (() => void) | undefined;
    // Below 768 px the panel is hidden by CSS, but this still mounts. Build
    // nothing until the panel has a size, so a phone pays nothing for it.
    const start = () => {
      if (stop || !sky.clientWidth) return;
      sky.append(canvas);
      try {
        stop = startGalaxy(canvas, {
          panel,
          still: reduced,
          onUnavailable: () => setFailed(true),
        });
      } catch {
        // Decoration must never take the sign-in screen down with it.
        setFailed(true);
      }
    };
    const observer = new ResizeObserver(start);
    observer.observe(sky);
    start();
    return () => {
      observer.disconnect();
      stop?.();
      canvas.remove();
    };
  }, [panelRef, reduced, failed]);

  return (
    <div aria-hidden="true" className="pointer-events-none absolute inset-0">
      <div
        className="absolute inset-y-0 left-0 -z-10"
        style={{ right: `calc(-1 * ${BLEED})`, background: BACKDROP[theme] }}
      />
      {failed ? (
        <RiskOrbit reduced={reduced} />
      ) : (
        <div
          ref={skyRef}
          data-testid="auth-galaxy"
          className="absolute inset-y-0 left-0"
          style={{ right: `calc(-1 * ${BLEED})`, maskImage: FADE, WebkitMaskImage: FADE }}
        />
      )}
    </div>
  );
}
