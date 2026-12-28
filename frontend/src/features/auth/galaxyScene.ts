// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The spiral galaxy behind the auth screens (#1887), in plain WebGL: no library,
// no image. Framework-free so that GalaxyVisual.tsx only has to mount it.
//
// Everything is one static buffer of points. The GPU moves them, so a frame costs
// the main thread a few uniforms and five draw calls.
//
// The disc is tilted along the same -38deg axis as the ring in the logo.

type Rgb = [number, number, number];
type Layer = 'far' | 'haze' | 'dust' | 'star' | 'risk';
type Point = [number, number];

export interface GalaxyOptions {
  /** The visible panel. The canvas may extend past it; the galaxy centres on it. */
  panel: HTMLElement;
  /** Draw one still frame and ignore the pointer (prefers-reduced-motion). */
  still: boolean;
  /** No WebGL, or its context was lost: the caller should show its fallback. */
  onUnavailable: () => void;
}

const FLOATS_PER_POINT = 10;
const LAYERS: Layer[] = ['far', 'haze', 'dust', 'star', 'risk'];

/** Angle of the ring in the logo, and how far the disc leans away from us. */
const ROLL = 0.663;
const LEAN = 0.98;

/** A frame slower than this, on average, is not smooth enough to keep. */
const SLOW_FRAME_MS = 40;
const FRAMES_PER_CHECK = 40;

const VERTEX = `
attribute vec4 a;attribute vec4 c;attribute vec2 e;
uniform vec2 res,ptr,mid,cur;uniform vec3 wave;uniform float t,unit,spin,far,hold,turn;varying vec4 v;varying float k;
void main(){v=c;k=e.y;float tw=1.;
 if(far>.5){gl_Position=vec4(a.xy+ptr*.012,0,1);tw=.65+.35*sin(t*(.4+e.x)+e.x*40.);gl_PointSize=max(a.w*unit,1.3);}
 else{float th=a.y-t*spin-turn,b=e.x*6.283;
  vec3 p=vec3(a.x*cos(th),a.z+.006*sin(t*.3+b),a.x*sin(th));
  float inc=${LEAN.toFixed(3)}+ptr.y*.20+.03*sin(t*.11);
  vec3 q=vec3(p.x,p.y*sin(inc)+p.z*cos(inc),p.z*sin(inc)-p.y*cos(inc));
  float ro=${ROLL.toFixed(3)}+ptr.x*.14;
  vec2 s=vec2(q.x*cos(ro)-q.y*sin(ro),q.x*sin(ro)+q.y*cos(ro));
  float w=1./(1.+q.z*.28);
  s*=w;
  // The cursor bends space: nearby stars move aside, swirl round it and brighten.
  vec2 d=s-cur;float l=length(d)+.0001,g=hold*exp(-l*l*22.);
  s+=(d/l*.085+vec2(-d.y,d.x)/l*.06)*g*smoothstep(0.,.10,l);
  v.rgb*=1.+g*(k>.5?1.3:.35);
  // A click sends a ripple outwards.
  vec2 o=s-wave.xy;float m=length(o)+.0001,x=(m-wave.z*.95)*11.,f=exp(-x*x)*exp(-wave.z*1.7)*step(.001,wave.z);
  s+=o/m*f*.11;v.rgb*=1.+f*1.6;
  gl_Position=vec4(mid+s*unit*2./res,0,1);
  if(k>.5)tw=.8+.2*sin(t*(.5+e.x*1.6)+b);
  float z=a.w*unit*w;gl_PointSize=max(z,1.3);if(k>.5)v.a*=clamp(z/1.3,.45,1.);}
 v.a*=tw;}`;

const FRAGMENT = `
precision mediump float;varying vec4 v;varying float k;
void main(){float d=length(gl_PointCoord-.5)*2.;if(d>1.)discard;
 float f=k>.5?1.-d*d:exp(-d*d*4.)-.0183;
 gl_FragColor=vec4(v.rgb*v.a*f,v.a*f);}`;

const mix = (a: Rgb, b: Rgb, t: number): Rgb => [
  a[0] + (b[0] - a[0]) * t,
  a[1] + (b[1] - a[1]) * t,
  a[2] + (b[2] - a[2]) * t,
];

const WHITE: Rgb = [1, 1, 1];
const WARM: Rgb = [1, 0.83, 0.62];
const PERIWINKLE: Rgb = [0.6, 0.68, 1];
const BLUE: Rgb = [0.25, 0.46, 1];
const VIOLET: Rgb = [0.6, 0.38, 1];
const PINK: Rgb = [1, 0.42, 0.66];

/** Warm core, blue arms, violet tips: the brand gradient, from the inside out. */
function colourAt(r: number): Rgb {
  if (r < 0.3) return mix(WARM, PERIWINKLE, r / 0.3);
  if (r < 0.65) return mix(PERIWINKLE, BLUE, (r - 0.3) / 0.35);
  return mix(BLUE, VIOLET, Math.min(1, (r - 0.65) / 0.4));
}

/** The severity ramp plus info, as [colour, orbit radius, start angle]. */
const RISKS: [Rgb, number, number][] = [
  [[1, 0.27, 0.23], 0.8, 0.4],
  [[1, 0.55, 0.16], 0.62, 1.9],
  [[1, 0.8, 0.24], 0.92, 3.0],
  [[0.22, 0.86, 0.55], 0.48, 4.1],
  [[0.35, 0.74, 1], 0.73, 5.3],
];

/** Builds the point buffer. Seeded, so the galaxy is the same on every visit. */
function buildPoints() {
  let state = 20261228;
  const rand = () => {
    state = (state + 0x6d2b79f5) | 0;
    let t = Math.imul(state ^ (state >>> 15), 1 | state);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
  const gauss = () => Math.sqrt(-2 * Math.log(1 - rand())) * Math.cos(2 * Math.PI * rand());
  /** Angle of spiral arm `k` (0 or 1) at radius `r`. */
  const arm = (r: number, k: number) => Math.log(r / 0.09) / Math.tan(0.3) + k * Math.PI;

  const layers: Record<Layer, number[]> = { far: [], haze: [], dust: [], star: [], risk: [] };
  const add = (
    layer: Layer,
    [r, angle, height]: [number, number, number],
    size: number,
    colour: Rgb,
    alpha: number,
    crisp: 0 | 1,
  ) => layers[layer].push(r, angle, height, size, ...colour, alpha, rand(), crisp);
  const times = (n: number, fn: (i: number) => void) => {
    for (let i = 0; i < n; i++) fn(i);
  };
  const turn = () => rand() * 2 * Math.PI;

  // Glow along the arms, a thin veil between them, and the core.
  times(1900, (i) => {
    const r = 0.1 + 0.88 * Math.pow(rand(), 0.8);
    const alpha = 0.034 * Math.min(1, r * 2.6) * (1.1 - r * 0.7);
    const at = arm(r, i & 1) + gauss() * 0.34;
    add(
      'haze',
      [r, at, gauss() * 0.008],
      0.13 + rand() * 0.17,
      colourAt(r + gauss() * 0.07),
      alpha,
      0,
    );
  });
  times(420, () => {
    const r = 0.12 + 0.75 * rand();
    add('haze', [r, turn(), 0], 0.2 + rand() * 0.2, colourAt(r + 0.1), 0.014 * (1.1 - r), 0);
  });
  times(170, () =>
    add(
      'haze',
      [Math.abs(gauss()) * 0.09, turn(), gauss() * 0.02],
      0.08 + rand() * 0.24,
      WARM,
      0.026,
      0,
    ),
  );

  // Dark dust lanes on the inner edge of each arm.
  times(1000, (i) => {
    const r = 0.13 + 0.66 * rand();
    const at = arm(r, i & 1) + 0.3 + gauss() * 0.055;
    add('dust', [r, at, 0], 0.025 + rand() * 0.05, [0, 0, 0], 0.13 * (1 - r * 0.7), 0);
  });

  // Stars: in the arms, across the disc, in the bulge; then the pink nebulae.
  times(24000, (i) => {
    const r = 0.07 + 0.95 * Math.pow(rand(), 0.85);
    const spur = rand() < 0.2 ? 0.75 * rand() : 0;
    const at = arm(r, i & 1) + spur + gauss() * (0.18 + 0.24 * rand());
    const size = 0.0022 + 0.0045 * Math.pow(rand(), 5);
    add(
      'star',
      [r, at, gauss() * 0.014],
      size,
      mix(colourAt(r), WHITE, rand() * 0.55),
      0.25 + 0.6 * rand(),
      1,
    );
  });
  times(11000, () => {
    const r = Math.min(1.25, -Math.log(1 - rand()) * 0.3);
    add(
      'star',
      [r, turn(), gauss() * 0.022],
      0.0024,
      mix(colourAt(r), WHITE, 0.3),
      0.12 + 0.38 * rand(),
      1,
    );
  });
  times(2600, () => {
    const r = Math.abs(gauss()) * 0.1;
    const height = gauss() * 0.045 * Math.exp(-r * 5);
    add(
      'star',
      [r, turn(), height],
      0.0025,
      mix(WARM, WHITE, rand() * 0.6),
      0.1 + 0.24 * rand(),
      1,
    );
  });
  times(110, (i) => {
    const r = 0.25 + 0.65 * rand();
    const at = arm(r, i & 1) + gauss() * 0.09;
    add('star', [r, at, 0], 0.022 + rand() * 0.028, rand() < 0.6 ? PINK : [0.55, 0.75, 1], 0.3, 0);
  });

  // Background sky: here the first two numbers are screen coordinates.
  times(420, () => {
    const size = 0.002 + 0.004 * Math.pow(rand(), 6);
    const colour = mix([0.75, 0.82, 1], [1, 0.9, 0.8], rand());
    add('far', [rand() * 2 - 1, rand() * 2 - 1, 0], size, colour, 0.15 + 0.6 * rand(), 1);
  });

  // The risks, each with its trail.
  for (const [colour, r, angle] of RISKS) {
    for (let j = 70; j > 0; j--) {
      const alpha = 0.2 * Math.pow(1 - j / 71, 2);
      add('risk', [r, angle + j * 0.0085, 0], 0.024 * (1 - j / 90), colour, alpha, 0);
    }
    add('risk', [r, angle, 0], 0.11, colour, 0.55, 0);
    add('risk', [r, angle, 0], 0.03, mix(colour, WHITE, 0.75), 1, 0);
  }

  const ranges = {} as Record<Layer, { first: number; count: number }>;
  let total = 0;
  for (const layer of LAYERS) {
    const count = layers[layer].length / FLOATS_PER_POINT;
    ranges[layer] = { first: total, count };
    total += count;
  }
  const data = new Float32Array(total * FLOATS_PER_POINT);
  for (const layer of LAYERS) data.set(layers[layer], ranges[layer].first * FLOATS_PER_POINT);
  return { data, ranges };
}

function link(gl: WebGLRenderingContext): WebGLProgram | null {
  const program = gl.createProgram();
  for (const [type, source] of [
    [gl.VERTEX_SHADER, VERTEX],
    [gl.FRAGMENT_SHADER, FRAGMENT],
  ] as const) {
    const shader = gl.createShader(type);
    if (!shader) return null;
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    gl.attachShader(program, shader);
  }
  gl.linkProgram(program);
  return gl.getProgramParameter(program, gl.LINK_STATUS) ? program : null;
}

const clamp = (v: number, limit: number) => Math.max(-limit, Math.min(limit, v));

/**
 * Starts the galaxy on `canvas`. Returns its teardown. When WebGL is not
 * available, starts nothing and calls `onUnavailable`.
 */
export function startGalaxy(
  canvas: HTMLCanvasElement,
  { panel, still, onUnavailable }: GalaxyOptions,
): () => void {
  const gl = canvas.getContext('webgl', {
    antialias: false,
    alpha: false,
    // No GPU: the plain orbit beats 42,000 points drawn by the CPU.
    failIfMajorPerformanceCaveat: true,
  });
  const program = gl && link(gl);
  if (!gl || !program) {
    onUnavailable();
    return () => {};
  }

  const { data, ranges } = buildPoints();
  gl.useProgram(program);
  gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
  gl.bufferData(gl.ARRAY_BUFFER, data, gl.STATIC_DRAW);
  for (const [name, size, offset] of [
    ['a', 4, 0],
    ['c', 4, 16],
    ['e', 2, 32],
  ] as const) {
    const location = gl.getAttribLocation(program, name);
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, size, gl.FLOAT, false, FLOATS_PER_POINT * 4, offset);
  }
  const uniform = (name: string) => gl.getUniformLocation(program, name);
  const u = {
    res: uniform('res'),
    ptr: uniform('ptr'),
    mid: uniform('mid'),
    cur: uniform('cur'),
    wave: uniform('wave'),
    t: uniform('t'),
    unit: uniform('unit'),
    spin: uniform('spin'),
    far: uniform('far'),
    hold: uniform('hold'),
    turn: uniform('turn'),
  };
  gl.enable(gl.BLEND);
  gl.clearColor(0.027, 0.031, 0.059, 1);

  // Sizes are in device pixels; positions are in galaxy radii, y up.
  let maxRatio = 2;
  let ratio = 1;
  let width = 0;
  let height = 0;
  let panelWidth = 0;
  const radius = () => Math.min(panelWidth * 0.57, height * 0.45);

  let clock = 14;
  let last = 0;
  let frame = 0;
  let frozen = still;

  const lean = { x: 0, y: 0, toX: 0, toY: 0 };
  const cursor = { x: 0, y: 0, toX: 0, toY: 0, hold: 0, over: false };
  const spin = { turn: 0, speed: 0 };
  const wave = { x: 0, y: 0, age: 0 };
  let grab: {
    id: number;
    angle: number;
    time: number;
    x: number;
    y: number;
    travel: number;
  } | null = null;

  const draw = () => {
    if (!width || !height) return;
    gl.viewport(0, 0, width, height);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.uniform2f(u.res, width, height);
    gl.uniform2f(u.ptr, lean.x, lean.y);
    gl.uniform2f(u.mid, panelWidth / width - 1, 0.05);
    gl.uniform2f(u.cur, cursor.x, cursor.y);
    gl.uniform3f(u.wave, wave.x, wave.y, wave.age);
    gl.uniform1f(u.t, clock);
    gl.uniform1f(u.unit, radius());
    gl.uniform1f(u.hold, cursor.hold);
    gl.uniform1f(u.turn, spin.turn);
    for (const layer of LAYERS) {
      gl.uniform1f(u.far, layer === 'far' ? 1 : 0);
      // The disc turns in about 75 s, the risks in about 42 s.
      gl.uniform1f(u.spin, layer === 'risk' ? 0.15 : 0.085);
      // Dust darkens what is behind it; everything else adds light.
      if (layer === 'dust') gl.blendFunc(gl.ZERO, gl.ONE_MINUS_SRC_ALPHA);
      else gl.blendFunc(gl.ONE, gl.ONE);
      gl.drawArrays(gl.POINTS, ranges[layer].first, ranges[layer].count);
    }
  };

  const step = (dt: number) => {
    clock += dt;
    lean.x += (lean.toX - lean.x) * dt * 2;
    lean.y += (lean.toY - lean.y) * dt * 2;
    const follow = 1 - Math.exp(-dt * 9);
    cursor.x += (cursor.toX - cursor.x) * follow;
    cursor.y += (cursor.toY - cursor.y) * follow;
    cursor.hold += ((cursor.over ? 1 : 0) - cursor.hold) * (1 - Math.exp(-dt * 5));
    if (!grab) {
      spin.turn += spin.speed * dt;
      spin.speed *= Math.exp(-dt * 1.4);
    }
    if (wave.age) wave.age = wave.age > 3 ? 0 : wave.age + dt;
  };

  const resize = () => {
    ratio = Math.min(window.devicePixelRatio || 1, maxRatio);
    width = canvas.width = Math.round(canvas.clientWidth * ratio);
    height = canvas.height = Math.round(canvas.clientHeight * ratio);
    panelWidth = panel.clientWidth * ratio;
    draw();
  };

  // On a machine that cannot keep up, halve the resolution first; if that is not
  // enough, stop on a still frame rather than stutter behind the password field.
  let checked = 0;
  let spent = 0;
  const watchSpeed = (ms: number) => {
    // A gap this long is a hidden tab or a blocked thread, not a slow GPU.
    if (ms > 1000) return;
    spent += ms;
    if (++checked < FRAMES_PER_CHECK) return;
    const slow = spent / checked > SLOW_FRAME_MS;
    checked = 0;
    spent = 0;
    if (!slow) return;
    if (ratio > 1) {
      maxRatio = 1;
      resize();
    } else {
      frozen = true;
    }
  };

  const loop = (now: number) => {
    const ms = now - last;
    last = now;
    step(Math.min(0.05, ms / 1000));
    draw();
    watchSpeed(ms);
    frame = frozen ? 0 : requestAnimationFrame(loop);
  };

  /** Runs only while there is something to see: visible tab, visible panel. */
  const sync = () => {
    const run = !frozen && !document.hidden && width > 0;
    if (run && !frame) {
      last = performance.now();
      frame = requestAnimationFrame(loop);
    } else if (!run && frame) {
      cancelAnimationFrame(frame);
      frame = 0;
    }
  };

  const at = (e: PointerEvent): Point => {
    const box = canvas.getBoundingClientRect();
    const unit = radius() / ratio;
    return [
      (e.clientX - box.left - panelWidth / ratio / 2) / unit,
      -(e.clientY - box.top - (height / ratio) * 0.475) / unit,
    ];
  };
  /** Angle within the tilted disc, so a grabbed star follows the hand. */
  const angleOf = ([x, y]: Point) =>
    Math.atan2(
      (y * Math.cos(ROLL) - x * Math.sin(ROLL)) / Math.cos(LEAN),
      x * Math.cos(ROLL) + y * Math.sin(ROLL),
    );

  const onMove = (e: PointerEvent) => {
    if (frozen) return;
    const point = at(e);
    if (!cursor.over && cursor.hold < 0.05) [cursor.x, cursor.y] = point;
    [cursor.toX, cursor.toY] = point;
    cursor.over = true;
    lean.toX = clamp(point[0], 1);
    lean.toY = clamp(point[1], 1);
    if (grab?.id !== e.pointerId) return;
    const angle = angleOf(point);
    const raw = angle - grab.angle;
    const delta = Math.atan2(Math.sin(raw), Math.cos(raw));
    const seconds = Math.max(0.008, (e.timeStamp - grab.time) / 1000);
    spin.turn -= delta;
    spin.speed = clamp(spin.speed * 0.6 - (delta / seconds) * 0.4, 3);
    const travel = grab.travel + Math.hypot(e.clientX - grab.x, e.clientY - grab.y);
    grab = { id: grab.id, angle, time: e.timeStamp, x: e.clientX, y: e.clientY, travel };
  };
  const onDown = (e: PointerEvent) => {
    // The quote can be selected and focused: a press there is not for the galaxy.
    if (frozen || grab || e.button !== 0 || (e.target as Element).closest('figure')) return;
    panel.setPointerCapture(e.pointerId);
    spin.speed = 0;
    grab = {
      id: e.pointerId,
      angle: angleOf(at(e)),
      time: e.timeStamp,
      x: e.clientX,
      y: e.clientY,
      travel: 0,
    };
  };
  const onRelease = (e: PointerEvent) => {
    if (grab?.id !== e.pointerId) return;
    if (e.timeStamp - grab.time > 90) spin.speed = 0;
    if (e.type === 'pointerup' && grab.travel < 6) {
      [wave.x, wave.y] = at(e);
      wave.age = 0.001;
    }
    grab = null;
    if (e.pointerType !== 'mouse') cursor.over = false;
  };
  // Otherwise a drag towards the form selects its text.
  const onMouseDown = (e: MouseEvent) => {
    if (!(e.target as Element).closest('figure')) e.preventDefault();
  };
  const onLeave = () => {
    cursor.over = false;
    lean.toX = 0;
    lean.toY = 0;
  };
  const onContextLost = () => onUnavailable();

  const observer = new ResizeObserver(() => {
    resize();
    sync();
  });
  observer.observe(canvas);
  canvas.addEventListener('webglcontextlost', onContextLost);
  document.addEventListener('visibilitychange', sync);
  if (!still) {
    panel.addEventListener('pointermove', onMove);
    panel.addEventListener('pointerdown', onDown);
    panel.addEventListener('pointerup', onRelease);
    panel.addEventListener('pointercancel', onRelease);
    // Fires last, and also when the browser takes the pointer without a release.
    panel.addEventListener('lostpointercapture', onRelease);
    panel.addEventListener('mousedown', onMouseDown);
    panel.addEventListener('pointerleave', onLeave);
  }
  resize();
  sync();

  return () => {
    if (frame) cancelAnimationFrame(frame);
    frame = 0;
    frozen = true;
    observer.disconnect();
    canvas.removeEventListener('webglcontextlost', onContextLost);
    document.removeEventListener('visibilitychange', sync);
    panel.removeEventListener('pointermove', onMove);
    panel.removeEventListener('pointerdown', onDown);
    panel.removeEventListener('pointerup', onRelease);
    panel.removeEventListener('pointercancel', onRelease);
    panel.removeEventListener('lostpointercapture', onRelease);
    panel.removeEventListener('mousedown', onMouseDown);
    panel.removeEventListener('pointerleave', onLeave);
    // Browsers cap live contexts; give this one back now, not at the next GC.
    gl.getExtension('WEBGL_lose_context')?.loseContext();
  };
}
