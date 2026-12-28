// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1887 — the galaxy is decoration behind a password field. What matters is what
// it does NOT do: move under reduced motion, draw while hidden, outlive the
// screen, or take the screen down when WebGL is missing. Its looks are checked
// in a browser; jsdom has no WebGL, so the context here is a recording stub.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { createRef } from 'react';

import { GalaxyVisual } from '../GalaxyVisual';

const drawArrays = vi.fn();
const uniform1f = vi.fn();
const uniform2f = vi.fn();
const uniform3f = vi.fn();
const loseContext = vi.fn();

/** A WebGL context where every call is a no-op, except those the tests read. */
function fakeGl(): WebGLRenderingContext {
  const known: Record<string, unknown> = {
    drawArrays,
    uniform1f,
    uniform2f,
    uniform3f,
    getUniformLocation: (_: unknown, name: string) => name,
    getProgramParameter: () => true,
    getExtension: () => ({ loseContext }),
  };
  return new Proxy(known, {
    get: (target, key: string) => target[key] ?? (() => ({})),
  }) as unknown as WebGLRenderingContext;
}

let frames: Map<number, FrameRequestCallback>;
const resized = new Set<() => void>();
let hidden = false;
let panelShown = true;
let now = 0;

/** The value last sent to a shader uniform. */
const sent = (fn: typeof uniform1f, name: string) =>
  (fn.mock.calls.findLast(([n]) => n === name)?.slice(1) ?? []) as number[];

/** Runs the pending animation frame, if there is one. */
function tick(ms = 16) {
  const pending = [...frames.values()];
  frames.clear();
  now += ms;
  act(() => pending.forEach((fn) => fn(now)));
}

function mount(reduced = false) {
  const panelRef = createRef<HTMLDivElement>();
  const ui = (r: boolean) => (
    <div ref={panelRef} data-testid="panel">
      <GalaxyVisual panelRef={panelRef} reduced={r} theme="dark" />
    </div>
  );
  return render(ui(reduced));
}

beforeEach(() => {
  frames = new Map();
  hidden = false;
  panelShown = true;
  now = 0;
  resized.clear();
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(private fn: () => void) {}
      observe = () => resized.add(this.fn);
      disconnect = () => resized.delete(this.fn);
    },
  );
  let id = 0;
  vi.stubGlobal('requestAnimationFrame', (fn: FrameRequestCallback) => {
    frames.set(++id, fn);
    return id;
  });
  vi.stubGlobal('cancelAnimationFrame', (n: number) => frames.delete(n));
  vi.spyOn(performance, 'now').mockImplementation(() => now);
  vi.spyOn(document, 'hidden', 'get').mockImplementation(() => hidden);
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(() =>
    panelShown ? 600 : 0,
  );
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(() =>
    panelShown ? 800 : 0,
  );
  HTMLElement.prototype.setPointerCapture = vi.fn();
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(fakeGl as never);
});

afterEach(() => {
  cleanup(); // before the mocks go: teardown calls them
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('GalaxyVisual', () => {
  it('draws and keeps animating', () => {
    mount();
    expect(screen.getByTestId('auth-galaxy').querySelector('canvas')).not.toBeNull();
    drawArrays.mockClear();
    tick();
    tick();
    expect(drawArrays).toHaveBeenCalledTimes(10); // five layers, two frames
  });

  it('spins when dragged', () => {
    mount();
    const panel = screen.getByTestId('panel');
    fireEvent.pointerDown(panel, { button: 0, clientX: 500, clientY: 380 });
    fireEvent.pointerMove(panel, { clientX: 300, clientY: 100 });
    tick();
    expect(Math.abs(sent(uniform1f, 'turn')[0])).toBeGreaterThan(0.1);
    fireEvent.pointerUp(panel, { clientX: 300, clientY: 100 });
    tick();
    expect(sent(uniform3f, 'wave')[2]).toBe(0); // a drag is not a click
  });

  it('drops the drag when the browser takes the pointer away', () => {
    mount();
    const panel = screen.getByTestId('panel');
    fireEvent.pointerDown(panel, { button: 0, clientX: 500, clientY: 380 });
    fireEvent.lostPointerCapture(panel);
    fireEvent.pointerMove(panel, { clientX: 300, clientY: 100 });
    tick();
    expect(sent(uniform1f, 'turn')[0]).toBeCloseTo(0);
  });

  it('pushes the stars and tilts under the cursor', () => {
    mount();
    tick();
    expect(sent(uniform1f, 'hold')[0]).toBe(0);
    fireEvent.pointerMove(screen.getByTestId('panel'), { clientX: 500, clientY: 100 });
    tick();
    expect(sent(uniform1f, 'hold')[0]).toBeGreaterThan(0);
    expect(sent(uniform2f, 'ptr')[0]).toBeGreaterThan(0);
    expect(sent(uniform2f, 'ptr')[1]).toBeGreaterThan(0);
  });

  it('sends a ripple on click', () => {
    mount();
    const panel = screen.getByTestId('panel');
    fireEvent.pointerDown(panel, { button: 0, clientX: 300, clientY: 380 });
    fireEvent.pointerUp(panel, { clientX: 300, clientY: 380 });
    tick();
    expect(sent(uniform3f, 'wave')[2]).toBeGreaterThan(0);
  });

  it('is a still image under reduced motion, and ignores the pointer', () => {
    mount(true);
    expect(drawArrays).toHaveBeenCalled();
    expect(frames.size).toBe(0);
    drawArrays.mockClear();
    fireEvent.pointerMove(screen.getByTestId('panel'), { clientX: 300, clientY: 100 });
    expect(frames.size).toBe(0);
    expect(drawArrays).not.toHaveBeenCalled();
  });

  it('falls back to the orbit without WebGL', () => {
    vi.mocked(HTMLCanvasElement.prototype.getContext).mockReturnValue(null);
    mount();
    expect(screen.getByTestId('auth-orbit')).toBeInTheDocument();
    expect(screen.queryByTestId('auth-galaxy')).toBeNull();
  });

  it('falls back to the orbit when the context is lost', () => {
    mount();
    const canvas = screen.getByTestId('auth-galaxy').querySelector('canvas');
    act(() => void canvas?.dispatchEvent(new Event('webglcontextlost')));
    expect(screen.getByTestId('auth-orbit')).toBeInTheDocument();
    expect(frames.size).toBe(0);
  });

  it('stops while the tab is hidden and resumes after', () => {
    mount();
    hidden = true;
    act(() => void document.dispatchEvent(new Event('visibilitychange')));
    expect(frames.size).toBe(0);
    hidden = false;
    act(() => void document.dispatchEvent(new Event('visibilitychange')));
    expect(frames.size).toBe(1);
  });

  it('survives a crash while starting', () => {
    vi.mocked(HTMLCanvasElement.prototype.getContext).mockImplementation(() => {
      throw new Error('driver');
    });
    mount();
    expect(screen.getByTestId('auth-orbit')).toBeInTheDocument();
  });

  it('builds nothing until the panel is displayed (from 768 px)', () => {
    panelShown = false;
    mount();
    expect(HTMLCanvasElement.prototype.getContext).not.toHaveBeenCalled();
    expect(frames.size).toBe(0);
    panelShown = true;
    act(() => [...resized].forEach((fn) => fn()));
    expect(HTMLCanvasElement.prototype.getContext).toHaveBeenCalledTimes(1);
    expect(frames.size).toBe(1);
  });

  it('stops and releases the context on unmount', () => {
    const { unmount } = mount();
    unmount();
    expect(frames.size).toBe(0);
    expect(loseContext).toHaveBeenCalledTimes(1);
  });

  it('settles on a still frame when the machine cannot keep up', () => {
    mount();
    for (let i = 0; i < 100; i++) tick(80);
    expect(frames.size).toBe(0);
  });
});
