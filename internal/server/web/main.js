import { Avatar } from "./avatar.js";
import { Rig } from "./rig.js";
import { words } from "./words.js";

const $ = (id) => document.getElementById(id);
const calm = matchMedia("(prefers-reduced-motion: reduce)");
const rig = new Rig(calm.matches);
calm.addEventListener("change", () => { rig.calm = calm.matches; });

let say = words.fr;
let avatar = null;
let theme = "";
let state = "";
let muted = false;
let lost = false;

const clock = () => performance.now() / 1000;

function status() {
  $("state").textContent = lost ? say.lost : state === "idle" && muted ? say.muted : (say[state] ?? "");
  const busy = ["thinking", "waiting", "speaking"].includes(state);
  $("stop").hidden = !busy;
  $("send").hidden = busy;
}

function dress(t) {
  if (JSON.stringify(t) === theme) return;
  theme = JSON.stringify(t);
  say = words[t.language];
  document.documentElement.lang = t.language;
  document.title = t.title;
  for (const k of ["primary", "accent", "background"]) document.documentElement.style.setProperty("--" + k, t.colors[k]);
  $("text").placeholder = say.place;
  $("text").setAttribute("aria-label", say.place);
  $("log").setAttribute("aria-label", say.log);
  for (const id of ["send", "stop", "mic"]) {
    $(id).title = say[id];
    $(id).setAttribute("aria-label", say[id]);
  }
  try {
    const old = $("avatar");
    const canvas = old.cloneNode();
    old.replaceWith(canvas);
    avatar = new Avatar(canvas, t);
  } catch (e) {
    console.error(e);
    avatar = null;
    message("notice", say.webgl);
  }
  status();
}

function message(role, text) {
  const log = $("log");
  const p = document.createElement("p");
  p.className = role;
  p.textContent = text;
  log.append(p);
  while (log.childElementCount > 200) log.firstElementChild.remove();
  log.scrollTo({ top: log.scrollHeight, behavior: calm.matches ? "auto" : "smooth" });
}

function delay(ms) {
  const bar = $("delay");
  bar.hidden = !ms;
  bar.firstElementChild.getAnimations().forEach((a) => a.cancel());
  if (ms) bar.firstElementChild.animate([{ transform: "scaleX(1)" }, { transform: "scaleX(0)" }], { duration: ms, fill: "forwards" });
}

const handlers = {
  hello: (e) => dress(e.theme),
  state(e) {
    state = e.value;
    rig.set(state, clock());
    delay(e.for_ms);
    if (state !== "thinking" && state !== "waiting") $("sources").textContent = "";
    status();
  },
  message(e) {
    message(e.role, e.text);
  },
  activity(e) {
    $("sources").textContent = (e.labels ?? []).join(", ");
  },
  speech(e) {
    rig.speak(e.levels, (e.hop_ms ?? 0) / 1000, clock() + (e.in_ms ?? 0) / 1000, e.reset);
  },
  gesture(e) {
    rig.gesture(e.name, clock());
  },
  mic(e) {
    muted = Boolean(e.muted);
    $("mic").setAttribute("aria-pressed", String(muted));
    status();
  },
  bye() {
    source.close();
    lost = true;
    status();
    window.close();
  },
};

async function send(command) {
  try {
    const r = await fetch("/command", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(command) });
    return r.ok;
  } catch {
    return false;
  }
}

const source = new EventSource("/events");
source.onopen = () => {
  lost = false;
  $("log").replaceChildren();
  status();
};
source.onerror = () => {
  lost = true;
  status();
};
source.onmessage = (m) => {
  const e = JSON.parse(m.data);
  handlers[e.type]?.(e);
};

$("ask").addEventListener("submit", async (e) => {
  e.preventDefault();
  const text = $("text").value.trim();
  if (!text) return;
  $("text").value = "";
  if (!(await send({ type: "ask", text }))) {
    $("text").value = text;
    message("notice", say.refused);
  }
});
$("stop").addEventListener("click", () => send({ type: "stop" }));
$("mic").addEventListener("click", () => send({ type: "mic", muted: !muted }));
addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !$("stop").hidden) send({ type: "stop" });
});
addEventListener("pointermove", (e) => {
  const c = $("avatar").getBoundingClientRect();
  const x = (e.clientX - (c.left + c.width / 2)) / (innerWidth / 2);
  const y = ((c.top + c.height * 0.4) - e.clientY) / (innerHeight / 2);
  rig.look(Math.max(-1, Math.min(1, x)), Math.max(-1, Math.min(1, y)), clock());
});

let last = clock();
function frame() {
  const now = clock();
  const pose = rig.step(now, Math.min(now - last, 0.1));
  last = now;
  if (avatar) avatar.draw(pose, now % 1000);
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);
