// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The sheet the lights are drawn on, between the links and the assets (#1948).

import {
  useCallback,
  useEffect,
  useImperativeHandle,
  useRef,
  type Ref,
  type RefObject,
} from 'react';

import { drawFlow, FLOW_COLORS, useFlowClock, type FlowLink, type FlowTone } from './linkFlow';

/** What to draw, and the camera. The view writes it, this reads it on each frame. */
export interface FlowScene {
  links: readonly FlowLink[];
  x: number;
  y: number;
  k: number;
}

export interface FlowHandle {
  /** Draws again now. The view calls it after a change, for when nothing moves. */
  redraw: () => void;
}

export function FlowCanvas({
  scene,
  width,
  height,
  playing,
  ref: handle,
}: {
  scene: RefObject<FlowScene>;
  width: number;
  height: number;
  playing: boolean;
  ref?: Ref<FlowHandle>;
}) {
  const ref = useRef<HTMLCanvasElement | null>(null);
  const colors = useRef<Record<FlowTone, string> | null>(null);
  const dpr = window.devicePixelRatio || 1;

  const draw = useCallback(
    (seconds: number) => {
      const canvas = ref.current;
      const ctx = canvas?.getContext('2d');
      if (!canvas || !ctx) return;
      if (!colors.current) {
        const styles = getComputedStyle(canvas);
        const read = (tone: FlowTone) => styles.getPropertyValue(FLOW_COLORS[tone]).trim();
        colors.current = { rest: read('rest'), hit: read('hit'), needs: read('needs') };
      }
      const { links, x, y, k } = scene.current;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, width, height);
      ctx.translate(x, y);
      ctx.scale(k, k);
      drawFlow(ctx, links, seconds, colors.current, 1 / k);
    },
    [scene, width, height, dpr],
  );
  const redraw = useFlowClock(playing, draw);
  useImperativeHandle(handle, () => ({ redraw }), [redraw]);

  useEffect(() => {
    const observer = new MutationObserver(() => {
      colors.current = null;
      redraw();
    });
    observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-theme', 'data-variant'],
    });
    return () => observer.disconnect();
  }, [redraw]);

  return (
    <canvas
      ref={ref}
      aria-hidden="true"
      data-testid="topo-flow-canvas"
      data-playing={playing}
      width={Math.round(width * dpr)}
      height={Math.round(height * dpr)}
      className="pointer-events-none absolute inset-0"
      style={{ width, height }}
    />
  );
}
