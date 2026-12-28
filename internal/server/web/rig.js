const NEUTRAL = { yaw: 0, pitch: 0, roll: 0, gazeX: 0, gazeY: 0, lids: 1, mouth: 0, smile: 0.25, round: 0, brow: 0, worry: 0, frown: 0, orbit: 0, glitch: 0, sigh: 0, skew: 0, reveal: 1, gain: 1 };

const SPEED = { yaw: 4, pitch: 4, roll: 4, gazeX: 16, gazeY: 16, lids: 9, mouth: 26, smile: 5, round: 14, brow: 7, worry: 6, frown: 6, orbit: 2.5, glitch: 5, sigh: 2, skew: 8, reveal: 1.6, gain: 3 };

const DROWSY = 60;

const LENGTH = { nod: 1.6, shake: 1.6, greet: 1.6, puzzled: 3 };

const wave = (t, ...f) => f.reduce((s, w, i) => s + Math.sin(t * w + i * 2.1), 0) / f.length;

export class Rig {
  constructor(calm) {
    this.calm = calm;
    this.pose = { ...NEUTRAL, reveal: calm ? 1 : 0, lids: 0 };
    this.state = "idle";
    this.since = 0;
    this.touched = 0;
    this.pointer = null;
    this.blink = 2;
    this.closing = 0;
    this.dart = { x: 0, y: 0, next: 0 };
    this.gestures = [];
    this.speech = [];
  }

  set(state, now) {
    if (state !== this.state) this.since = now;
    this.state = state;
    this.touched = now;
  }

  gesture(name, now) {
    this.gestures.push({ name, start: now });
    this.touched = now;
  }

  look(x, y, now) {
    this.pointer = { x, y, at: now };
  }

  speak(levels, hop, start, reset) {
    if (reset) this.speech = [];
    if (levels?.length) this.speech.push({ levels, hop, start });
  }

  level(now) {
    while (this.speech.length && now > this.speech[0].start + this.speech[0].levels.length * this.speech[0].hop) this.speech.shift();
    for (const s of this.speech) {
      const at = (now - s.start) / s.hop;
      if (at < 0) return 0;
      const i = Math.floor(at);
      const a = s.levels[i] ?? 0, b = s.levels[i + 1] ?? 0;
      return a + (b - a) * (at - i);
    }
    return 0;
  }

  target(now) {
    const t = now - this.since;
    const g = { ...NEUTRAL };
    const loud = this.level(now);
    const sway = this.calm ? 0 : 1;
    g.yaw = 0.05 * wave(now, 0.31, 0.53) * sway;
    g.pitch = 0.02 * wave(now, 0.27, 0.61) * sway;
    g.roll = 0.015 * wave(now, 0.23, 0.41) * sway;
    if (this.pointer && now - this.pointer.at < 6 && this.state !== "thinking") {
      g.yaw += this.pointer.x * 0.22;
      g.pitch -= this.pointer.y * 0.1;
      g.gazeX = this.pointer.x * 0.36;
      g.gazeY = this.pointer.y * 0.24;
    }
    switch (this.state) {
      case "idle":
        if (now - this.touched > DROWSY) {
          g.lids = 0.42;
          g.pitch += 0.12;
          g.gazeY = -0.12;
          g.gain = 0.65;
          g.smile = 0.15;
        }
        break;
      case "hearing":
        g.roll += 0.15;
        g.yaw += 0.1;
        g.pitch += 0.03;
        g.brow = 0.35;
        g.lids = 1.08;
        g.gazeX = -0.08;
        g.gain = 1.15;
        break;
      case "thinking": {
        const s = Math.sin(t * 0.55) >= 0 ? 1 : -1;
        g.yaw += 0.2 * s;
        g.pitch -= 0.11;
        g.roll -= 0.05 * s;
        g.gazeX = 0.32 * s;
        g.gazeY = 0.3;
        g.frown = 0.6;
        g.smile = 0;
        g.round = 0.25;
        g.orbit = 1;
        break;
      }
      case "waiting":
        g.yaw += 0.26;
        g.pitch += 0.05;
        g.roll += 0.05;
        g.gazeX = 0.34;
        g.gazeY = 0.08;
        g.lids = 0.68;
        g.brow = 0.35;
        g.smile = -0.35;
        g.sigh = Math.max(0, Math.sin(t * 1.3)) * (t < 5 ? 1 : 0.4);
        g.orbit = 0.45;
        break;
      case "speaking":
        g.yaw += 0.06 * wave(now, 1.1, 1.9) * sway;
        g.pitch += (0.03 * wave(now, 1.7, 2.6) + loud * 0.05) * sway;
        g.roll += 0.03 * wave(now, 0.9, 1.4) * sway;
        g.brow = 0.15 + loud * 0.25;
        g.gain = 1.05 + loud * 0.18;
        break;
      case "asking":
        g.roll -= 0.09;
        g.pitch -= 0.02;
        g.brow = 0.85;
        g.worry = 0.25;
        g.smile = 0.45;
        g.gain = 1.15;
        break;
      case "error":
        g.pitch += 0.24;
        g.gazeY = -0.22;
        g.lids = 0.62;
        g.worry = 1;
        g.smile = -0.7;
        g.glitch = t < 2.5 ? 1 : 0.18;
        g.gain = 0.8;
        break;
    }
    g.mouth = loud;
    if (loud > 0.02) {
      g.round += Math.max(0, wave(now, 5.3, 8.1)) * 0.45 * loud;
      g.smile *= 0.5;
    }
    return g;
  }

  step(now, dt) {
    const g = this.target(now);
    if (!this.calm && now > this.dart.next) {
      const wide = this.state === "speaking" || this.state === "idle" ? 0.07 : 0.035;
      this.dart = { x: (Math.random() * 2 - 1) * wide, y: (Math.random() * 2 - 1) * wide * 0.6, next: now + 0.6 + Math.random() * 2.2 };
    }
    g.gazeX += this.dart.x;
    g.gazeY += this.dart.y;
    const p = this.pose;
    for (const k in g) p[k] += (g[k] - p[k]) * (1 - Math.exp(-SPEED[k] * dt));
    const out = { ...p };
    if (now > this.blink) {
      this.closing = now;
      this.blink = now + (Math.random() < 0.15 ? 0.28 : 2.2 + Math.random() * 3.6);
    }
    const b = (now - this.closing) / 0.17;
    if (b >= 0 && b < 1) out.lids *= Math.abs(1 - 2 * b);
    this.gestures = this.gestures.filter((q) => now - q.start < LENGTH[q.name]);
    for (const q of this.gestures) {
      const t = (now - q.start) / LENGTH[q.name];
      const fade = Math.sin(Math.PI * t);
      if (q.name === "nod") {
        out.pitch += Math.sin(t * Math.PI * 4) * 0.2 * fade;
        out.smile += 0.5 * fade;
      } else if (q.name === "shake") {
        out.yaw += Math.sin(t * Math.PI * 5) * 0.3 * fade;
        out.frown += 0.8 * fade;
        out.smile -= 0.5 * fade;
      } else if (q.name === "greet") {
        out.pitch += 0.26 * fade;
        out.brow += 0.6 * fade;
        out.smile += 0.6 * fade;
      } else if (q.name === "puzzled") {
        const hold = Math.min(1, t * 9, (1 - t) * 5);
        out.skew += hold;
        out.roll -= 0.17 * hold;
        out.yaw += 0.2 * hold;
        out.pitch -= 0.1 * hold;
        out.gazeX -= 0.3 * hold;
        out.round += 0.55 * hold;
        out.smile -= 0.9 * hold;
        out.brow += 0.4 * hold;
      }
    }
    return out;
  }
}
