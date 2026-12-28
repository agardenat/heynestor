const QUIET = ["", "idle", "hearing"];

export class Rest {
  constructor(delay) {
    this.delay = delay;
    this.state = "";
    this.until = 0;
    this.inside = false;
    this.level = 0;
  }

  touch(now, hold = 0) {
    this.until = Math.max(this.until, now + hold + this.delay);
  }

  set(state, now, hold) {
    if (state !== "hearing" && !(state === "idle" && QUIET.includes(this.state) && !hold)) this.touch(now, hold);
    this.state = state;
  }

  hover(inside, now) {
    if (this.inside && !inside) this.touch(now);
    this.inside = inside;
  }

  ghost(now, writing) {
    return this.delay > 0 && !this.inside && !writing && QUIET.includes(this.state) && now > this.until;
  }

  step(ghost, dt) {
    this.level = ghost ? Math.min(1, this.level + dt / 0.9) : Math.max(0, this.level - dt / 0.2);
    return this.level;
  }
}
