import { Avatar } from "./avatar.js";
import { Options } from "./options.js";
import { Rest } from "./rest.js";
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
const native = globalThis.webkit?.messageHandlers?.heynestor;
const rest = new Rest(native ? Number(new URLSearchParams(location.search).get("fade")) / 1000 || 0 : 0);
const order = (m) => native?.postMessage(m);
rest.touch(clock());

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
  $("panel").setAttribute("aria-label", say.options);
  for (const id of ["send", "stop", "mic", "options", "pin", "minimize", "close"]) {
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
    rest.set(state, clock(), (e.for_ms ?? 0) / 1000);
    delay(e.for_ms);
    if (state !== "thinking" && state !== "waiting") $("sources").textContent = "";
    status();
  },
  message(e) {
    rest.touch(clock());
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
    rest.touch(clock());
    $("mic").setAttribute("aria-pressed", String(muted));
    status();
  },
  options: (e) => options.set(e.options ?? []),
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

const options = new Options($("options"), $("panel"), send);
options.opened = () => rest.touch(clock(), 30);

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

if (native) {
  document.documentElement.classList.add("native");
  document.body.classList.add("framed");
  const mac = navigator.platform.startsWith("Mac");
  document.body.classList.toggle("mac", mac);
  for (const id of ["minimize", "close"]) {
    $(id).hidden = false;
    $(id).addEventListener("click", () => order(id));
  }
  $("pin").hidden = location.hash === "#nopin";
  $("pin").addEventListener("click", () => {
    const on = $("pin").getAttribute("aria-pressed") !== "true";
    $("pin").setAttribute("aria-pressed", String(on));
    order(on ? "pin" : "unpin");
  });
  addEventListener("pin", (e) => $("pin").setAttribute("aria-pressed", String(e.detail)));
  addEventListener("contextmenu", (e) => {
    if (mac || !e.target.closest?.("#stage")) return;
    e.preventDefault();
    order("menu");
  });
  const edge = (e) => mac ? "" : (e.clientY < 6 ? "n" : e.clientY >= innerHeight - 6 ? "s" : "") + (e.clientX < 6 ? "w" : e.clientX >= innerWidth - 6 ? "e" : "");
  addEventListener("pointermove", (e) => {
    const d = edge(e);
    document.documentElement.style.cursor = d && d + "-resize";
    document.body.style.pointerEvents = d ? "none" : "";
  });
  addEventListener("mousedown", (e) => {
    if (e.button !== 0) return;
    const d = edge(e);
    if (d) {
      e.preventDefault();
      order("size:" + d);
    } else if (e.target.closest?.("#stage")) {
      e.preventDefault();
      document.activeElement?.blur();
      order("move");
    }
  });
  const root = document.documentElement;
  if (!mac) {
    root.addEventListener("pointerenter", () => rest.hover(true, clock()));
    root.addEventListener("pointermove", () => rest.hover(true, clock()));
    root.addEventListener("pointerleave", () => rest.hover(false, clock()));
  }
  addEventListener("hover", (e) => rest.hover(e.detail, clock()));
  addEventListener("keydown", () => rest.touch(clock()));
  order("ready");
}

let last = clock();
let ghost = false;
function frame() {
  const now = clock();
  const quiet = !lost && avatar !== null && rest.ghost(now, $("text").value !== "");
  if (quiet !== ghost) {
    ghost = quiet;
    if (ghost) options.toggle(false);
    document.body.classList.toggle("ghost", ghost);
    order(ghost ? "ghost" : "solid");
  }
  const pose = rig.step(now, Math.min(now - last, 0.1));
  pose.ghost = rest.step(ghost, Math.min(now - last, 0.1));
  last = now;
  if (avatar) avatar.draw(pose, now % 1000);
  if (ghost && rest.level === 1) setTimeout(requestAnimationFrame, 50, frame);
  else requestAnimationFrame(frame);
}
requestAnimationFrame(frame);
