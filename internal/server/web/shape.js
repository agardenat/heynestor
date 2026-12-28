export const FLOATS = 16;

export const KIND = { skin: 0, eye: 1, lidTop: 2, lidLow: 3, brow: 4, lipTop: 5, lipLow: 6, extra: 7, orbit: 8, beam: 9 };

export const EYE = { x: 0.255, y: 0.05, z: 0.535, r: 0.155 };

const MOUTH = -0.475;

function random(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
const mix = (a, b, t) => a + (b - a) * t;
const smooth = (a, b, v) => {
  const t = clamp((v - a) / (b - a), 0, 1);
  return t * t * (3 - 2 * t);
};
const union = (a, b, k) => {
  const h = clamp(0.5 + (0.5 * (b - a)) / k, 0, 1);
  return mix(b, a, h) - k * h * (1 - h);
};
const carve = (a, b, k) => -union(-a, b, k);

function ellipsoid(x, y, z, cx, cy, cz, rx, ry, rz) {
  const dx = (x - cx) / rx, dy = (y - cy) / ry, dz = (z - cz) / rz;
  const k0 = Math.hypot(dx, dy, dz);
  const k1 = Math.hypot(dx / rx, dy / ry, dz / rz);
  return k1 < 1e-6 ? -Math.min(rx, ry, rz) : (k0 * (k0 - 1)) / k1;
}

function capsule(x, y, z, a, b, ra, rb) {
  const bx = b[0] - a[0], by = b[1] - a[1], bz = b[2] - a[2];
  const px = x - a[0], py = y - a[1], pz = z - a[2];
  const h = clamp((px * bx + py * by + pz * bz) / (bx * bx + by * by + bz * bz), 0, 1);
  return Math.hypot(px - bx * h, py - by * h, pz - bz * h) - mix(ra, rb, h);
}

export function head(x, y, z) {
  const s = Math.abs(x);
  let d = ellipsoid(s, y, z, 0, 0.3, -0.1, 0.71, 0.76, 0.83);
  d = union(d, ellipsoid(s, y, z, 0, -0.3, 0.12, 0.53, 0.6, 0.56), 0.22);
  d = union(d, capsule(s, y, z, [0.42, -0.42, -0.02], [0.13, -0.79, 0.42], 0.16, 0.13), 0.16);
  d = union(d, ellipsoid(s, y, z, 0, -0.8, 0.47, 0.17, 0.12, 0.13), 0.12);
  d = union(d, ellipsoid(s, y, z, 0.37, -0.13, 0.42, 0.17, 0.13, 0.17), 0.14);
  d = union(d, capsule(s, y, z, [0, 0.235, 0.665], [0.36, 0.26, 0.55], 0.075, 0.06), 0.1);
  d = carve(d, ellipsoid(s, y, z, 0.26, 0.05, 0.8, 0.17, 0.115, 0.17), 0.09);
  d = union(d, capsule(s, y, z, [0, 0.2, 0.655], [0, -0.15, 0.85], 0.06, 0.08), 0.09);
  d = union(d, ellipsoid(s, y, z, 0.075, -0.2, 0.765, 0.065, 0.055, 0.08), 0.07);
  d = union(d, ellipsoid(s, y, z, 0, -0.475, 0.6, 0.2, 0.12, 0.1), 0.1);
  d = union(d, ellipsoid(s, y, z, 0.71, 0.03, -0.08, 0.05, 0.17, 0.11), 0.04);
  return d;
}

function body(x, y, z) {
  const s = Math.abs(x);
  let d = capsule(s, y, z, [0, -0.55, -0.12], [0, -1.5, -0.2], 0.33, 0.36);
  d = union(d, capsule(s, y, z, [0, -1.72, -0.2], [0.98, -1.88, -0.22], 0.3, 0.27), 0.28);
  return union(d, ellipsoid(s, y, z, 0, -2.15, -0.12, 0.98, 0.62, 0.46), 0.2);
}

function normal(f, x, y, z) {
  const e = 0.004;
  const n = [f(x + e, y, z) - f(x - e, y, z), f(x, y + e, z) - f(x, y - e, z), f(x, y, z + e) - f(x, y, z - e)];
  const l = Math.hypot(...n) || 1;
  return [n[0] / l, n[1] / l, n[2] / l];
}

function settle(f, p) {
  let n = [0, 0, 1];
  for (let i = 0; i < 7; i++) {
    const d = f(p[0], p[1], p[2]);
    n = normal(f, p[0], p[1], p[2]);
    p[0] -= n[0] * d;
    p[1] -= n[1] * d;
    p[2] -= n[2] * d;
    if (Math.abs(d) < 0.001) break;
  }
  return n;
}

function cast(f, r, center, radius, lens) {
  const h = r() * 2 - 1, a = r() * 2 * Math.PI, q = Math.sqrt(1 - h * h);
  let d = [Math.cos(a) * q, h, Math.sin(a) * q];
  if (lens) {
    d = [(r() - 0.5) * lens, (r() - 0.5) * lens, -1];
    const l = Math.hypot(...d);
    d = d.map((v) => v / l);
  }
  const up = Math.abs(d[1]) < 0.9 ? [0, 1, 0] : [1, 0, 0];
  const s = [d[1] * up[2] - d[2] * up[1], d[2] * up[0] - d[0] * up[2], d[0] * up[1] - d[1] * up[0]];
  const sl = Math.hypot(...s);
  for (let k = 0; k < 3; k++) s[k] /= sl;
  const t = [d[1] * s[2] - d[2] * s[1], d[2] * s[0] - d[0] * s[2], d[0] * s[1] - d[1] * s[0]];
  const w = Math.sqrt(r()) * radius, b = r() * 2 * Math.PI;
  const p = [0, 1, 2].map((k) => center[k] - d[k] * radius * 1.2 + s[k] * Math.cos(b) * w + t[k] * Math.sin(b) * w);
  for (let i = 0, gone = 0; i < 40 && gone < radius * 2.6; i++) {
    const e = f(p[0], p[1], p[2]);
    if (e < 0.003) return p;
    const step = Math.max(e * 0.9, 0.003);
    gone += step;
    for (let k = 0; k < 3; k++) p[k] += d[k] * step;
  }
  return null;
}

const jaw = (x, y, z) => {
  const s = smooth(0.17, 0.42, Math.abs(x));
  return smooth(MOUTH + 0.004 + 0.32 * s, MOUTH - 0.004 - 0.2 * s, y) * smooth(-0.15, 0.3, z);
};

class Cloud {
  constructor(capacity) {
    this.data = new Float32Array(capacity * FLOATS);
    this.count = 0;
    this.cut = Infinity;
    this.top = 0;
  }
  add(pos, n, headWeight, jawWeight, tint, size, kind = 0, side = 0, u = 0, v = 0, seed = 0, glow = 1, over = false) {
    if (!over && pos[1] > this.cut && headWeight === 1 && kind !== KIND.eye) return;
    if (kind < KIND.orbit && pos[1] > this.top) this.top = pos[1];
    const i = this.count * FLOATS;
    if (i + FLOATS > this.data.length) return;
    this.data.set([pos[0], pos[1], pos[2], n[0], n[1], n[2], headWeight, jawWeight, tint, size, kind, side, u, v, seed, glow], i);
    this.count++;
  }
}

const neck = (y) => smooth(-1.45, -0.7, y);

function skin(c, r, total) {
  let p = null;
  for (let i = 0; i < total; i++) {
    if (p && i % 2) p = [-p[0], p[1], p[2]];
    else p = cast(head, r, [0, 0.05, 0], 1.15, i % 10 < 4 ? 0.5 : 0);
    if (!p) continue;
    if (p[1] < -0.78 && p[2] < 0.12) continue;
    const n = normal(head, ...p);
    const s = Math.abs(p[0]);
    const inEye = Math.hypot((s - EYE.x) / 0.155, (p[1] - EYE.y) / 0.09) < 1 && p[2] > 0.4;
    const inLips = Math.hypot(s / 0.2, (p[1] - MOUTH) / 0.05) < 1 && p[2] > 0.5;
    if (inEye || inLips) continue;
    c.add(p, n, 1, jaw(...p), 0, 1, KIND.skin, 0, 0, 0, r(), 1);
  }
}

function bust(c, r, total) {
  let p = null;
  for (let i = 0; i < total; i++) {
    if (p && i % 2) p = [-p[0], p[1], p[2]];
    else p = cast(body, r, [0, -1.6, -0.15], 1.5, i % 6 < 2 ? 0.6 : 0);
    if (!p || p[1] < -2.5 || p[1] > -0.62 || head(...p) < 0) continue;
    const fade = smooth(-2.45, -1.7, p[1]);
    if (r() > 0.25 + 0.75 * fade) continue;
    c.add(p, normal(body, ...p), neck(p[1]), 0, 0, 1, KIND.skin, 0, 0, 0, r(), 0.3 + 0.6 * fade);
  }
}

function eyes(c, r) {
  for (const side of [-1, 1]) {
    for (let i = 0; i < 1500; i++) {
      const u = Math.acos(1 - r() * 0.75), v = r() * 2 * Math.PI;
      c.add([0, 0, 0], [0, 0, 1], 1, 0, 0.35, 0.8, KIND.eye, side, u, v, r(), u > 0.5 ? 0.42 : 0);
    }
    for (let i = 0; i < 700; i++) {
      const u = 0.2 + Math.sqrt(r()) * 0.27, v = r() * 2 * Math.PI;
      c.add([0, 0, 0], [0, 0, 1], 1, 0, 0.1, 0.8, KIND.eye, side, u, v, r(), 0.55 + 0.25 * Math.sin(v * 22));
    }
    for (let i = 0; i < 260; i++) {
      c.add([0, 0, 0], [0, 0, 1], 1, 0, 0.4, 0.8, KIND.eye, side, 0.47 + r() * 0.03, r() * 2 * Math.PI, r(), 1.1);
    }
    for (let i = 0; i < 40; i++) {
      c.add([0, 0, 0], [0, 0, 1], 1, 0, 1, 1.1, KIND.eye, side, 0.22 + r() * 0.06, 0.95 + r() * 0.35, r(), 2.6);
    }
    for (const kind of [KIND.lidTop, KIND.lidLow]) {
      for (let i = 0; i < 1100; i++) {
        c.add([0, 0, 0], [0, 0, 1], 1, 0, 0, 0.9, kind, side, r() * 2 - 1, r(), r(), 0.9);
      }
      for (let i = 0; i < (kind === KIND.lidTop ? 420 : 200); i++) {
        c.add([0, 0, 0], [0, 0, 1], 1, 0, 0.8, 0.9, kind, side, r() * 2 - 1, 0, r(), kind === KIND.lidTop ? 1.3 : 0.6);
      }
    }
  }
}

function brows(c, r) {
  for (const side of [-1, 1]) {
    for (let i = 0; i < 620; i++) {
      const u = r();
      const thick = 0.034 * (1 - 0.65 * u);
      const p = [side * mix(0.1, 0.45, u), 0.245 + 0.055 * Math.sin(u * 2.3) + (r() * 2 - 1) * thick, 0.8];
      const n = settle(head, p);
      const lift = 0.012 + r() * 0.012;
      c.add([p[0] + n[0] * lift, p[1] + n[1] * lift, p[2] + n[2] * lift], n, 1, 0, 0.65, 0.9, KIND.brow, side, u, 0, r(), 1);
    }
  }
}

function lips(c, r) {
  for (const kind of [KIND.lipTop, KIND.lipLow]) {
    for (let i = 0; i < 1100; i++) {
      const u = r() * 2 - 1, v = r();
      const bow = kind === KIND.lipTop ? 0.062 * (1 - u * u) * (1 - 0.3 * Math.exp(-u * u * 60)) : 0.07 * (1 - u * u);
      const p = [u * 0.205, MOUTH + (kind === KIND.lipTop ? 1 : -1) * (v * bow + 0.003), 0.8];
      const n = settle(head, p);
      const puff = 0.028 * Math.sin(Math.PI * clamp(v * 0.9 + 0.1, 0, 1)) * (1 - u * u);
      const edge = v < 0.12 ? 0.9 : 0.5;
      c.add([p[0] + n[0] * puff, p[1] + n[1] * puff, p[2] + n[2] * puff], n, 1, kind === KIND.lipLow ? 1 : 0, 0.18, 0.85, kind, 0, u, v, r(), edge);
    }
  }
}

function strand(c, r, from, n, steps, step, tint, glow, weight) {
  const p = [...from];
  const dir = [...n];
  for (let i = 0; i < steps; i++) {
    const w = weight(p, i / steps);
    c.add(p, n, w[0], w[1], tint, 0.85, KIND.extra, 0, 0, i / steps, r(), glow * (1 - 0.35 * (i / steps)));
    step(p, dir, i / steps);
  }
}

const extras = {
  short_hair(c, r) {
    for (let i = 0; i < 3600; i++) {
      const a = r() * 2 * Math.PI, e = Math.asin(mix(-0.35, 1, r()));
      const p = [Math.cos(a) * Math.cos(e) * 0.71, 0.3 + Math.sin(e) * 0.76, Math.sin(a) * Math.cos(e) * 0.83 - 0.1];
      const n = settle(head, p);
      const line = p[2] > 0 ? mix(0.3, 0.66, smooth(0, 0.42, p[2])) + 0.07 * smooth(0.1, 0.4, Math.abs(p[0] - 0.2)) * smooth(0.6, 0.3, p[2]) : mix(0.3, -0.45, smooth(0, -0.35, p[2]));
      if (p[1] < line) continue;
      const part = p[0] > 0.2 ? 1 : -1;
      const near = smooth(0, 0.16, Math.abs(p[0] - 0.2));
      const high = 0.03 + 0.075 * near * smooth(0.2, 0.75, p[1]);
      const tone = 0.7 + r() * 0.9;
      strand(c, r, p, n, 9, (q, d, t) => {
        q[0] += part * 0.026;
        q[1] -= 0.006;
        q[2] -= 0.022;
        const m = settle(head, q);
        const lift = high * (0.55 + 0.6 * Math.sin(t * Math.PI));
        for (let k = 0; k < 3; k++) q[k] += m[k] * lift;
      }, 0.12, tone, () => [1, 0]);
    }
  },
  long_hair(c, r) {
    for (let i = 0; i < 4200; i++) {
      const side = r() < 0.5 ? -1 : 1;
      const fringe = i % 5 === 0;
      const turn = fringe ? r() * 0.98 : mix(0.95, Math.PI, Math.pow(r(), 0.95));
      const grow = 0.035 + r() * 0.12;
      const phase = turn * 5 + r() * 0.5, sway = 0.012 + r() * 0.012;
      const end = mix(-1.15, -1.75, r());
      const tone = 0.55 + r() * 1.25;
      const x = Math.sin(turn) * side, z = Math.cos(turn);
      const p = [0, 0, 0], offset = r() * 0.05;
      for (let e = 1.45 - offset; e > (fringe ? 0.68 : 0.05); e -= 0.05) {
        p[0] = x * Math.cos(e) * (0.71 + grow);
        p[1] = 0.3 + Math.sin(e) * (0.76 + grow);
        p[2] = z * Math.cos(e) * (0.83 + grow) - 0.1;
        c.add(p, [x * Math.cos(e), Math.sin(e), z * Math.cos(e)], 1, 0, 0.15, 0.85, KIND.extra, 0, 0, 0, r(), tone);
      }
      if (fringe) continue;
      const from = p[1];
      for (let y = from; y > end; y -= 0.036) {
        const t = (from - y) / (from - end);
        const q = [
          p[0] + side * (0.05 * Math.sin(t * Math.PI) - 0.05 * t) + sway * 2 * Math.sin(y * 7 + phase),
          y,
          p[2] + (z > -0.2 ? 0.16 * t : 0.05 * t) + sway * 2 * Math.cos(y * 6 + phase),
        ];
        const e = body(...q);
        if (e < 0.05) {
          const m = normal(body, ...q);
          for (let k = 0; k < 3; k++) q[k] += m[k] * (0.05 - e);
        }
        c.add(q, [x, 0.1, z], mix(0.35, 1, smooth(-1.5, -0.1, y)), 0, 0.15, 0.85, KIND.extra, 0, 0, 0, r(), tone * (1 - 0.5 * t));
      }
    }
  },
  beard(c, r) {
    for (let i = 0; i < 9500; i++) {
      const p = cast(head, r, [0, -0.5, 0.2], 0.75, i % 2 ? 0.9 : 0);
      if (!p) continue;
      const s = Math.abs(p[0]);
      const top = s < 0.2 ? -0.575 : mix(-0.52, 0.0, smooth(0.2, 0.56, s));
      if (p[1] > top || p[2] < -0.02) continue;
      const n = normal(head, ...p);
      const chin = smooth(0.42, 0.05, s) * smooth(-0.5, -0.8, p[1]);
      const long = 5 + Math.floor(r() * 4 + 12 * chin);
      const wave = p[0] * 14 + r() * 0.8;
      const w = Math.max(jaw(...p), smooth(-0.4, -0.7, p[1]));
      const tone = 0.6 + r() * 1.2;
      strand(c, r, p, n, long, (q, d, t) => {
        const out = 0.02 * (1 - t);
        q[0] += n[0] * out - p[0] * 0.018 * t + 0.007 * Math.sin(wave + t * 7);
        q[1] += Math.min(n[1], 0) * out - 0.026;
        q[2] += n[2] * out - 0.004 * t;
      }, 0.12, tone, () => [1, w]);
    }
  },
  moustache(c, r) {
    for (let i = 0; i < 1100; i++) {
      const side = r() < 0.5 ? -1 : 1;
      const u = r();
      const from = [side * mix(0.012, 0.15, u), mix(-0.335, -0.375, u) + (r() - 0.5) * 0.075 * (1 - 0.4 * u), 0.85];
      const n = settle(head, from);
      const curl = mix(0.7, 1.15, r());
      strand(c, r, [from[0] + n[0] * 0.03, from[1] + n[1] * 0.03, from[2] + n[2] * 0.04], n, 8, (q, d, t) => {
        q[0] += side * 0.02 * curl;
        q[1] += (-0.011 + 0.03 * t * t) * curl;
        q[2] -= 0.013 * t * curl;
      }, 0.3, 0.42 + r() * 0.3, () => [1, 0]);
    }
  },
  bowtie(c, r) {
    for (let i = 0; i < 5200; i++) {
      const side = r() < 0.5 ? -1 : 1;
      const u = Math.sqrt(r()), v = r() * 2 - 1;
      const half = mix(0.05, 0.17, smooth(0, 1, u));
      const fold = Math.abs(Math.sin(v * 5)) * 0.03 * (1 - u);
      const edge = u > 0.95 || Math.abs(v) > 0.94;
      const p = [side * (0.05 + u * 0.33), -1.33 + v * half, 0.36 - u * 0.05 + 0.05 * Math.sin(u * Math.PI) + fold];
      c.add(p, [side * -0.15, v * 0.3, 0.94], 0.15, 0, edge ? 0.9 : 0.55, 0.95, KIND.extra, 1, 0, 0, r(), edge ? 1.5 : 0.7);
    }
    for (let i = 0; i < 700; i++) {
      const a = r() * Math.PI * 2, h = r() * 2 - 1;
      c.add([Math.cos(a) * 0.055, -1.33 + h * 0.065, 0.38 + Math.sin(a) * 0.04], [Math.cos(a), 0, Math.sin(a)], 0.15, 0, 0.9, 0.95, KIND.extra, 1, 0, 0, r(), 1.3);
    }
    for (const side of [-1, 1]) {
      for (let i = 0; i < 900; i++) {
        const u = r(), v = r();
        const p = [side * mix(0.06, 0.3, u), mix(-1.2, -1.06, u * v + (1 - u) * 0.1 * v), mix(0.3, 0.12, u)];
        c.add(p, [side * 0.3, 0.2, 0.9], 0.3, 0, 0.7, 0.85, KIND.extra, 0, 0, 0, r(), 0.8);
      }
      for (let i = 0; i < 700; i++) {
        const t = r();
        const p = [side * mix(0.32, 0.1, t), mix(-1.42, -2.3, t), 0.9];
        const n = settle(body, p);
        const wide = r() * 0.1 * Math.sin(Math.PI * clamp(t * 1.2, 0, 1));
        p[0] += side * wide;
        c.add([p[0] + n[0] * 0.02, p[1], p[2] + n[2] * 0.03], n, 0, 0, 0.5, 0.85, KIND.extra, 0, 0, 0, r(), 1.1 * smooth(-2.4, -1.9, p[1]));
      }
    }
  },
  bowler(c, r) {
    const tilt = (p, n, glow, tint) => {
      const a = -0.07, y = p[1] - 0.6;
      const turn = (q) => [q[0] * Math.cos(a) - q[1] * Math.sin(a), q[0] * Math.sin(a) + q[1] * Math.cos(a), q[2]];
      const m = turn([p[0], y, p[2]]);
      c.add([m[0], m[1] + 0.6, m[2]], turn(n), 1, 0, tint, 1, KIND.extra, 0, 0, 0, r(), glow, true);
    };
    const curl = (a, w) => 0.13 * Math.pow(Math.abs(Math.cos(a)), 1.5) * w * w - 0.05 * Math.abs(Math.sin(a)) * w;
    for (let i = 0; i < 15000; i++) {
      const a = r() * 2 * Math.PI, h = r();
      const e = Math.pow(Math.max(0, 1 - Math.pow(h, 2.6)), 1 / 2.6);
      const n = [Math.cos(a) * e, h * h, Math.sin(a) * e];
      const l = Math.hypot(...n);
      if (r() > 0.45 + 0.55 * e) continue;
      const band = h < 0.24;
      tilt([Math.cos(a) * e * 0.765, 0.6 + h * 0.6, Math.sin(a) * e * 0.885 - 0.1], n.map((v) => v / l), band ? 1.15 : 0.62, band ? 0.6 : 0.05);
    }
    for (let i = 0; i < 11000; i++) {
      const a = r() * 2 * Math.PI, w = Math.sqrt(r());
      const grow = w * 0.25;
      const rim = w > 0.94;
      const n = [-Math.cos(a) * w * 0.5, 0.6, Math.sin(a) * 0.45 + 0.25];
      const l = Math.hypot(...n);
      tilt([Math.cos(a) * (0.765 + grow), 0.6 + curl(a, w), Math.sin(a) * (0.885 + grow) - 0.1], n.map((v) => v / l), rim ? 1.9 : 0.8, rim ? 0.45 : 0.08);
    }
  },
  glasses(c, r) {
    for (const side of [-1, 1]) {
      for (let i = 0; i < 900; i++) {
        const t = r() * 2 * Math.PI, q = 0.185 + (r() - 0.5) * 0.018;
        c.add([side * 0.27 + Math.cos(t) * q, 0.04 + Math.sin(t) * q * 0.86, 0.83 - Math.abs(Math.cos(t)) * 0.02], [0, 0, 1], 1, 0, 1, 0.9, KIND.extra, 0, 0, 0, r(), 1.6);
      }
      for (let i = 0; i < 420; i++) {
        const t = r();
        c.add([side * mix(0.455, 0.75, smooth(0, 0.35, t)), 0.06, mix(0.8, -0.05, t)], [side, 0, 0.3], 1, 0, 1, 0.85, KIND.extra, 0, 0, 0, r(), 1.1);
      }
    }
    for (let i = 0; i < 160; i++) {
      const t = r() * 2 - 1;
      c.add([t * 0.09, 0.075 - t * t * 0.02, 0.86], [0, 0, 1], 1, 0, 1, 0.9, KIND.extra, 0, 0, 0, r(), 1.6);
    }
  },
};

function around(c, r) {
  for (let i = 0; i < 1500; i++) {
    c.add([0, 0, 0], [0, 0, 1], 0, 0, r(), 0.9, KIND.orbit, i % 3, r(), r(), r(), 1.2);
  }
  for (let i = 0; i < 4200; i++) {
    c.add([0, 0, 0], [0, 0, 1], 0, 0, 0, 0.9, KIND.beam, i % 4 === 0 ? 1 : 0, r(), r(), r(), 0.5);
  }
}

function mesh(c, r, m) {
  const areas = [];
  let total = 0;
  const faces = m.triangles.map((t) => {
    const [a, b, d] = t.map((i) => m.vertices[i]);
    const u = b.map((v, k) => v - a[k]), v = d.map((w, k) => w - a[k]);
    const n = [u[1] * v[2] - u[2] * v[1], u[2] * v[0] - u[0] * v[2], u[0] * v[1] - u[1] * v[0]];
    const l = Math.hypot(...n);
    areas.push((total += l));
    return { a, u, v, n: n.map((q) => q / (l || 1)) };
  });
  const weight = { head: [1, 0], jaw: [1, 1], body: [0, 0] }[m.attach];
  for (let i = 0; i < m.points; i++) {
    const at = r() * total;
    let low = 0, high = areas.length - 1;
    while (low < high) {
      const mid = (low + high) >> 1;
      if (areas[mid] < at) low = mid + 1;
      else high = mid;
    }
    const f = faces[low];
    let s = r(), t = r();
    if (s + t > 1) { s = 1 - s; t = 1 - t; }
    c.add(f.a.map((q, k) => q + f.u[k] * s + f.v[k] * t), f.n, ...weight, 0.5, 1, KIND.extra, m.gradient ? 1 : 0, 0, 0, r(), m.glow || 1, true);
  }
}

export function build(accessories, meshes = []) {
  const c = new Cloud(600000);
  const r = random(7);
  if (accessories.includes("bowler")) c.cut = 0.66;
  skin(c, r, 170000);
  bust(c, r, 100000);
  eyes(c, r);
  brows(c, r);
  lips(c, r);
  for (const name of accessories) extras[name]?.(c, r);
  for (const m of meshes) mesh(c, r, m);
  around(c, r);
  return { top: c.top, data: c.data.subarray(0, c.count * FLOATS), count: c.count };
}
