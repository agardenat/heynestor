import { build, FLOATS, EYE } from "./shape.js";

const VERTEX = `#version 300 es
precision highp float;
layout(location=0) in vec3 aPos;
layout(location=1) in vec3 aNormal;
layout(location=2) in vec4 aBase;
layout(location=3) in vec4 aPart;
layout(location=4) in vec2 aMore;
uniform mat4 uProjection;
uniform vec3 uCamera;
uniform vec3 uHead;
uniform vec2 uGaze;
uniform vec4 uFace;
uniform vec4 uBrow;
uniform vec4 uFx;
uniform float uTime;
uniform float uScale;
uniform float uDepth;
uniform float uReveal;
out float vLight;
out float vTint;
out float vAlpha;
out float vRamp;

const vec3 PIVOT = vec3(0., -.82, -.14);
const vec3 HINGE = vec3(0., -.2, -.02);
const vec3 EYE = vec3(${EYE.x}, ${EYE.y}, ${EYE.z});
const float RADIUS = ${EYE.r};

mat3 rx(float a) { float c = cos(a), s = sin(a); return mat3(1.,0.,0., 0.,c,s, 0.,-s,c); }
mat3 ry(float a) { float c = cos(a), s = sin(a); return mat3(c,0.,-s, 0.,1.,0., s,0.,c); }
mat3 rz(float a) { float c = cos(a), s = sin(a); return mat3(c,s,0., -s,c,0., 0.,0.,1.); }
float hash(float v) { return fract(sin(v * 91.345) * 47453.545); }

float arc(float h) { return cos(clamp(h, -1.02, 1.02) * 1.5); }
float topEdge(float h, float open) { return mix(-.2, .42, open) * arc(h); }
float lowEdge(float h, float open) { return mix(-.24, -.36, open) * arc(h); }

void main() {
  vec3 p = aPos, n = aNormal;
  float headWeight = aBase.x, jawWeight = aBase.y;
  float kind = aPart.x, side = aPart.y, u = aPart.z, v = aPart.w;
  float seed = aMore.x, glow = aMore.y;
  float shown = 1.;
  vTint = aBase.z;
  vRamp = kind == 7. && side == 1. ? clamp(.5 + aPos.x / 1.7, 0., 1.) : -1.;
  vec3 eye = vec3(EYE.x * side, EYE.yz);
  float lids = uFace.x * (1. + uFx.z * side * .5) - abs(uFx.z) * .12;

  if (kind == 1.) {
    vec3 d = vec3(sin(u) * cos(v), sin(u) * sin(v), cos(u));
    d = ry(uGaze.x) * rx(-uGaze.y) * d;
    float h = atan(d.x, d.z), e = asin(clamp(d.y, -1., 1.));
    if (e > topEdge(h, lids) || e < lowEdge(h, lids) || abs(h) > 1.04) shown = 0.;
    p = eye + d * RADIUS;
    n = d;
  } else if (kind == 2. || kind == 3.) {
    float h = u * 1.05;
    float e = kind == 2. ? mix(topEdge(h, lids), .95, v) : mix(lowEdge(h, lids), -.85, v);
    vec3 d = vec3(sin(h) * cos(e), sin(e), cos(h) * cos(e));
    p = eye + d * RADIUS * 1.07;
    n = normalize(d + vec3(0., 0., .4));
  } else if (kind == 4.) {
    p.y += uBrow.x * .09 + uBrow.y * (1. - u) * .09 - uBrow.z * (1. - u) * .06;
    p.y += uFx.z * side * .085;
    p.z += .01;
  } else if (kind == 5. || kind == 6.) {
    float bend = u * u;
    p.y += uFace.z * (bend * .06 - .012);
    p.x *= 1. + uFace.z * .1 - uFace.w * .28;
    p.z += uFace.w * .05 * (1. - bend);
    if (kind == 5.) p.y += uFace.y * .022 * (1. - bend);
    p.x += uFx.z * .06;
    p.y += uFx.z * u * .035;
    jawWeight *= 1. - bend * .8;
  } else if (kind == 0. && p.z > .3) {
    float near = exp(-(pow(abs(p.x) - .24, 2.) * 40. + pow(p.y + .46, 2.) * 60.));
    p.y += uFace.z * near * .035;
  }

  if (jawWeight > 0.) {
    mat3 j = rx(uFace.y * .2 * jawWeight);
    p = HINGE + j * (p - HINGE);
    n = j * n;
  }

  if (kind == 8.) {
    float a = u * 6.2832 + uTime * (1.1 + side * .35);
    float w = 1.05 + side * .13 + (v - .5) * .05;
    vec3 o = vec3(cos(a) * w, (seed - .5) * .03, sin(a) * w);
    o = rz((side - 1.) * .35) * rx(.25 + side * .1) * o;
    p = o + vec3(0., .15, -.05);
    n = vec3(0.);
    float tail = fract(u - uTime * 0.);
    shown = uFx.x * (.25 + .75 * tail);
  } else if (kind == 9.) {
    if (side == 1.) {
      float ring = floor(v * 3.) / 3.;
      float a = u * 6.2832 + uTime * .15 * (ring > .4 ? -1. : 1.);
      float w = .95 + ring * .5 + seed * .015;
      p = vec3(cos(a) * w, -2.62, sin(a) * w);
      shown = 1.3 - ring * .6;
    } else {
      float rise = fract(v + uTime * (.05 + .05 * seed));
      float a = u * 6.2832;
      float w = mix(.55, 1.45, rise) * sqrt(hash(seed));
      p = vec3(cos(a) * w, -2.62 + rise * 1.5, sin(a) * w);
      shown = (1. - rise) * .55;
    }
    n = vec3(0.);
  } else {
    float breath = sin(uTime * 1.35) * .012 + uFx.w * .035;
    p.y += breath * smoothstep(-2.6, -1.5, p.y);
    p.z += breath * .8 * (1. - headWeight);
    mat3 m = ry(uHead.x * headWeight) * rx(uHead.y * headWeight) * rz(uHead.z * headWeight);
    p = PIVOT + m * (p - PIVOT);
    n = m * n;
  }

  float line = floor(p.y * 34.);
  float jump = step(.9, hash(line + floor(uTime * 14.))) * uFx.y;
  p.x += (hash(line * 1.7 + floor(uTime * 20.)) - .5) * .35 * jump;
  float edge = uReveal * 5.4 - 2.8;
  float dust = smoothstep(edge, edge + .5, p.y);
  p += (vec3(hash(seed), hash(seed + 1.), hash(seed + 2.)) - .5) * dust * 1.1;
  if (kind != 9.) shown *= 1. - dust;

  vec3 look = uCamera - p;
  float dist = length(look);
  look /= dist;
  float facing = 1.;
  float light = 1.;
  if (dot(n, n) > .1) {
    float d = dot(n, look);
    facing = smoothstep(-.08, .22, d);
    float key = max(dot(n, normalize(vec3(-.55, .65, .75))), 0.);
    float rim = pow(1. - max(d, 0.), 2.6);
    light = .1 + key * key * .85 + rim * .75;
  }
  float scan = .84 + .16 * sin(p.y * 95. - uTime * 2.2);
  float sweep = exp(-pow((p.y - (fract(uTime * .11) * 5. - 3.)) * 7., 2.)) * .55;
  float flick = 1. - uFx.y * .45 * step(.55, hash(floor(uTime * 18.)));
  float twinkle = .8 + .4 * hash(seed + floor(uTime * 3. + seed * 9.) * .01);
  vLight = light * glow * (scan + sweep) * flick * twinkle;
  vTint = clamp(vTint + sweep * .25, 0., 1.);
  vAlpha = facing * shown;
  gl_Position = uProjection * vec4(p - uCamera, 1.);
  float size = aBase.w * uScale / dist;
  if (uDepth > .5) {
    gl_Position = uProjection * vec4((p - uCamera) * (1. + .045 / dist), 1.);
    size *= kind == 0. ? 2.8 : 2.2;
    if (kind >= 8. || facing * shown < .5) shown = 0.;
  }
  gl_PointSize = max(size, 1.);
  if (vAlpha < .01 || shown < .01) gl_Position = vec4(2., 2., 2., 1.);
}`;

const FRAGMENT = `#version 300 es
precision highp float;
uniform vec3 uPrimary;
uniform vec3 uAccent;
uniform float uDepth;
uniform float uGhost;
uniform float uGain;
uniform vec3 uRamp[8];
uniform float uSteps;
in float vRamp;
in float vLight;
in float vTint;
in float vAlpha;
out vec4 color;
void main() {
  float d = length(gl_PointCoord - .5) * 2.;
  if (d > 1.) discard;
  if (uDepth > .5) { color = vec4(0.); return; }
  float soft = 1. - d * d;
  vec3 base = mix(uPrimary, uAccent, vTint);
  if (vRamp >= 0. && uSteps > .5) {
    float at = vRamp * (uSteps - 1.);
    int i = int(min(floor(at), max(uSteps - 2., 0.)));
    base = mix(uRamp[i], uRamp[min(i + 1, int(uSteps) - 1)], clamp(at - float(i), 0., 1.));
  }
  vec3 lit = base * vLight * vAlpha * soft * uGain;
  color = vec4(lit, mix(1., max(lit.r, max(lit.g, lit.b)), uGhost));
}`;

const UNIFORMS = ["uProjection", "uCamera", "uHead", "uGaze", "uFace", "uBrow", "uFx", "uTime", "uScale", "uDepth", "uGhost", "uReveal", "uPrimary", "uAccent", "uGain", "uRamp", "uSteps"];

function shader(gl, type, source) {
  const s = gl.createShader(type);
  gl.shaderSource(s, source);
  gl.compileShader(s);
  if (!gl.getShaderParameter(s, gl.COMPILE_STATUS) && !gl.isContextLost()) throw new Error(gl.getShaderInfoLog(s));
  return s;
}

export function rgb(hex) {
  return [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
}

export class Avatar {
  constructor(canvas, theme) {
    this.canvas = canvas;
    this.theme = theme;
    const start = performance.now();
    this.cloud = build(theme.accessories, theme.meshes);
    console.debug(`${this.cloud.count} points, ${Math.round(performance.now() - start)} ms`);
    this.gl = canvas.getContext("webgl2", { alpha: true, premultipliedAlpha: true, antialias: false, powerPreference: "low-power" });
    if (!this.gl) throw new Error("WebGL2");
    canvas.addEventListener("webglcontextlost", (e) => { e.preventDefault(); this.lost = true; });
    canvas.addEventListener("webglcontextrestored", () => { this.lost = false; this.prepare(); });
    this.prepare();
  }

  prepare() {
    const gl = this.gl;
    const p = gl.createProgram();
    gl.attachShader(p, shader(gl, gl.VERTEX_SHADER, VERTEX));
    gl.attachShader(p, shader(gl, gl.FRAGMENT_SHADER, FRAGMENT));
    gl.linkProgram(p);
    if (!gl.getProgramParameter(p, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(p));
    gl.useProgram(p);
    this.at = Object.fromEntries(UNIFORMS.map((u) => [u, gl.getUniformLocation(p, u)]));
    gl.bindVertexArray(gl.createVertexArray());
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, this.cloud.data, gl.STATIC_DRAW);
    let offset = 0;
    [3, 3, 4, 4, 2].forEach((size, i) => {
      gl.enableVertexAttribArray(i);
      gl.vertexAttribPointer(i, size, gl.FLOAT, false, FLOATS * 4, offset * 4);
      offset += size;
    });
    gl.uniform3fv(this.at.uPrimary, rgb(this.theme.colors.primary));
    gl.uniform3fv(this.at.uAccent, rgb(this.theme.colors.accent));
    const ramp = this.theme.colors.accessories ?? [];
    gl.uniform1f(this.at.uSteps, ramp.length);
    if (ramp.length) gl.uniform3fv(this.at.uRamp, ramp.flatMap(rgb));
    this.back = rgb(this.theme.colors.background);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.blendFunc(gl.ONE, gl.ONE);
  }

  draw(pose, time) {
    if (this.lost) return;
    const gl = this.gl, at = this.at, c = this.canvas;
    const ratio = Math.min(devicePixelRatio || 1, 2);
    const w = Math.max(1, Math.round(c.clientWidth * ratio)), h = Math.max(1, Math.round(c.clientHeight * ratio));
    if (c.width !== w || c.height !== h) { c.width = w; c.height = h; }
    gl.viewport(0, 0, w, h);
    const top = Math.max(1.2, this.cloud.top) + 0.2, bottom = -2.86;
    const aspect = w / h, tall = top - bottom, wide = 3.1, fov = 0.42;
    const f = 1 / Math.tan(fov / 2);
    const z = Math.max(tall, wide / aspect) * f / 2;
    const near = z - 4, far = z + 4;
    gl.uniformMatrix4fv(at.uProjection, false, [f / aspect, 0, 0, 0, 0, f, 0, 0, 0, 0, (far + near) / (near - far), -1, 0, 0, (2 * far * near) / (near - far), 0]);
    gl.uniform3f(at.uCamera, 0, (top + bottom) / 2, z);
    gl.uniform3f(at.uHead, pose.yaw, pose.pitch, pose.roll);
    gl.uniform2f(at.uGaze, pose.gazeX, pose.gazeY);
    gl.uniform4f(at.uFace, pose.lids, pose.mouth, pose.smile, pose.round);
    gl.uniform4f(at.uBrow, pose.brow, pose.worry, pose.frown, 0);
    gl.uniform4f(at.uFx, pose.orbit, pose.glitch, pose.skew, pose.sigh);
    gl.uniform1f(at.uTime, time);
    gl.uniform1f(at.uReveal, pose.reveal);
    const unit = (h * f) / 2;
    gl.uniform1f(at.uScale, unit * 0.0135);
    gl.uniform1f(at.uGain, pose.gain * 0.95);
    const solid = 1 - (pose.ghost ?? 0);
    gl.uniform1f(at.uGhost, 1 - solid);
    gl.clearColor(...this.back.map((v) => v * solid), solid);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.colorMask(false, false, false, false);
    gl.depthMask(true);
    gl.disable(gl.BLEND);
    gl.uniform1f(at.uDepth, 1);
    gl.drawArrays(gl.POINTS, 0, this.cloud.count);
    gl.colorMask(true, true, true, true);
    gl.depthMask(false);
    gl.enable(gl.BLEND);
    gl.uniform1f(at.uDepth, 0);
    gl.drawArrays(gl.POINTS, 0, this.cloud.count);
  }
}
