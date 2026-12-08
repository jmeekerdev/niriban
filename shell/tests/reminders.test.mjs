import { test } from "node:test";
import assert from "node:assert/strict";
import { evaluate, defaults, upcoming } from "../lib/reminders.mjs";

const at = (h, m) => new Date(2026, 11, 8, h, m); // a Tuesday
const working = (task = "OPS-1", extra = {}) => ({ current: { label: "Terminal: x", task, ...extra } });
const away = { current: null };

function run(steps, cfg = defaults()) {
  let mem = {}, fired = [];
  for (const [now, state] of steps) {
    const r = evaluate(now, state, cfg, mem);
    mem = r.mem;
    fired.push(...r.fire.map(f => `${now.getHours()}:${String(now.getMinutes()).padStart(2, "0")} ${f.kind}`));
  }
  return fired;
}

function minutes(from, to, state, step = 5) {
  const out = [];
  for (let t = from; t <= to; t += step) out.push([at(9, 0 + t), typeof state === "function" ? state(t) : state]);
  return out;
}

test("break nudge after 90 continuous minutes, then every 20", () => {
  const fired = run(minutes(0, 140, working()));
  assert.deepEqual(fired, ["10:30 break", "10:50 break", "11:10 break"]);
});

test("a long enough away period resets the break clock", () => {
  const fired = run(minutes(0, 140, t => (t >= 60 && t < 70 ? away : working())));
  assert.deepEqual(fired, [], "the clock restarts at 10:10, so no nudge by 11:20");
});

test("short away blips do not reset it", () => {
  const fired = run(minutes(0, 95, t => (t === 30 ? away : working())));
  assert.deepEqual(fired, ["10:30 break"]);
});

test("unassigned nudge after 45 minutes without a task, not during meetings", () => {
  const cfg = { ...defaults(), breakAfterMin: 0 };
  assert.deepEqual(run(minutes(0, 50, working("")), cfg), ["9:45 unassigned"]);
  assert.deepEqual(run(minutes(0, 50, working("", { meeting: true })), cfg), []);
  assert.deepEqual(run(minutes(0, 50, t => working(t < 30 ? "" : "OPS-2")), cfg), []);
});

test("timed reminders fire once on matching days, even if the shell started a little late", () => {
  const cfg = { ...defaults(), breakAfterMin: 0, unassignedAfterMin: 0, timed: [{ at: "09:45", text: "Standup", days: [1, 2, 3, 4, 5] }, { at: "09:50", text: "Weekend only", days: [0, 6] }] };
  assert.deepEqual(run([[at(9, 44), away], [at(9, 47), away], [at(9, 52), away]], cfg), ["9:47 timed"]);
  assert.deepEqual(run([[at(10, 30), away]], cfg), [], "too late: missed reminders are not replayed hours later");
});

test("timed reminder carries its text and action", () => {
  const cfg = { ...defaults(), timed: [{ at: "17:00", text: "Wrap up", action: "today" }] };
  const r = evaluate(at(17, 0), away, cfg, {});
  assert.equal(r.fire[0].body, "Wrap up");
  assert.equal(r.fire[0].action, "today");
});

test("disconnected daemon (null state) fires nothing and keeps memory", () => {
  const r = evaluate(at(9, 0), null, defaults(), { activeSince: 1 });
  assert.deepEqual(r.fire, []);
  assert.equal(r.mem.activeSince, 1);
});

test("an unobserved gap such as a suspend also counts as a break", () => {
  const steps = minutes(0, 80, working()).concat([[at(10, 40), working()], [at(11, 0), working()]]);
  assert.deepEqual(run(steps), []);
});

test("upcoming lists today's later timed reminders in order", () => {
  const timed = [
    { at: "16:00", text: "Timesheet" },
    { at: "09:45", text: "Standup", days: [1, 2, 3, 4, 5] },
    { at: "13:30", text: "Review", days: [0] },
    { at: "08:00", text: "Already gone" },
  ];
  const tue = new Date(2026, 11, 8, 9, 0);
  assert.deepEqual(upcoming(tue, timed).map(r => r.text), ["Standup", "Timesheet"]);
  assert.deepEqual(upcoming(new Date(2026, 11, 8, 9, 45), timed).map(r => r.text), ["Standup", "Timesheet"]);
  assert.deepEqual(upcoming(new Date(2026, 11, 8, 17, 0), timed), []);
  assert.deepEqual(upcoming(tue, undefined), []);
});
