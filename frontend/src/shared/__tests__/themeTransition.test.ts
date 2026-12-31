// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { changeTheme } from '../themeTransition';

const root = document.documentElement;
let finish: Array<() => void>;
const start = vi.fn((run: () => void) => {
  run();
  return {
    ready: Promise.resolve(),
    finished: new Promise<void>((resolve) => finish.push(resolve)),
  };
});

function reducedMotion(matches: boolean) {
  vi.stubGlobal(
    'matchMedia',
    vi.fn(() => ({ matches })),
  );
}

beforeEach(() => {
  finish = [];
  start.mockClear();
  reducedMotion(false);
  Object.assign(document, { startViewTransition: start });
});

afterEach(async () => {
  finish.forEach((done) => done());
  await Promise.resolve();
  Reflect.deleteProperty(document, 'startViewTransition');
  vi.unstubAllGlobals();
  root.removeAttribute('style');
  root.classList.remove('vt-theme');
});

describe('changeTheme', () => {
  it('opens from the centre of the pressed control and cleans up after itself', async () => {
    const button = document.createElement('button');
    button.getBoundingClientRect = () => new DOMRect(100, 20, 40, 40);
    const update = vi.fn();

    changeTheme(update, button);

    expect(update).toHaveBeenCalledOnce();
    expect(root.style.getPropertyValue('--vt-x')).toBe('120px');
    expect(root.style.getPropertyValue('--vt-y')).toBe('40px');
    expect(root).toHaveClass('vt-theme');

    finish[0]();
    await vi.waitFor(() => expect(root).not.toHaveClass('vt-theme'));
  });

  it('keeps the class while a second transition is still running', async () => {
    changeTheme(vi.fn());
    changeTheme(vi.fn());
    finish[0]();
    await new Promise((resolve) => setTimeout(resolve));
    expect(root).toHaveClass('vt-theme');
    finish[1]();
    await vi.waitFor(() => expect(root).not.toHaveClass('vt-theme'));
  });

  it('changes the theme with no transition under reduced motion', () => {
    reducedMotion(true);
    const update = vi.fn();
    changeTheme(update);
    expect(update).toHaveBeenCalledOnce();
    expect(start).not.toHaveBeenCalled();
  });

  it('changes the theme in a browser without View Transitions', () => {
    Reflect.deleteProperty(document, 'startViewTransition');
    const update = vi.fn();
    changeTheme(update);
    expect(update).toHaveBeenCalledOnce();
  });
});
