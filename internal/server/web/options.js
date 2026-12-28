export class Options {
  constructor(button, panel, send) {
    this.button = button;
    this.panel = panel;
    this.send = send;
    this.shape = "";
    this.values = {};
    this.opened = () => {};
    button.addEventListener("click", () => this.toggle(panel.hidden));
    panel.addEventListener("change", (e) => this.choose(e.target));
    addEventListener("mousedown", (e) => {
      if (!panel.hidden && !panel.contains(e.target) && !button.contains(e.target)) this.toggle(false);
    });
    addEventListener("keydown", (e) => {
      if (e.key !== "Escape" || panel.hidden) return;
      e.stopImmediatePropagation();
      this.toggle(false);
      button.focus();
    }, true);
  }

  toggle(open) {
    if (open === !this.panel.hidden) return;
    this.panel.hidden = !open;
    this.button.setAttribute("aria-expanded", String(open));
    if (!open) return;
    this.opened();
    this.send({ type: "options" });
  }

  async choose(select) {
    this.opened();
    if (!(await this.send({ type: "option", id: select.dataset.id, value: select.value }))) select.value = this.values[select.dataset.id];
  }

  set(list) {
    this.button.hidden = list.length === 0;
    if (list.length === 0) this.toggle(false);
    const shape = JSON.stringify(list.map(({ id, label, choices }) => [id, label, choices]));
    if (shape !== this.shape) {
      this.shape = shape;
      const focused = this.panel.contains(document.activeElement) ? document.activeElement.dataset.id : "";
      this.panel.replaceChildren(...list.map(row));
      this.select(focused)?.focus();
    }
    this.values = Object.fromEntries(list.map((o) => [o.id, o.value]));
    for (const o of list) this.select(o.id).value = o.value;
  }

  select(id) {
    return [...this.panel.querySelectorAll("select")].find((s) => s.dataset.id === id);
  }
}

function row(o) {
  const label = document.createElement("label");
  const name = document.createElement("span");
  const select = document.createElement("select");
  name.textContent = o.label;
  select.dataset.id = o.id;
  select.append(...o.choices.map((c) => new Option(c.label, c.value)));
  label.append(name, select);
  return label;
}
