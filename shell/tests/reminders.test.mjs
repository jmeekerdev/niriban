import { test } from "node:test";
import assert from "node:assert/strict";
import { fromLegacy, fresh, remember, same, defaults } from "../lib/reminders.mjs";

test("shell.json's old reminder settings become the daemon's", () => {
  const s = { dailyGoalHours: 7.5, breakAfterMin: 60, breakRepeatMin: 15, awayResetMin: 10, unassignedAfterMin: 0,
    timedReminders: [{ at: "09:45", text: "Standup", days: [1, 2, 3, 4, 5] }, { at: "17:00", text: "Wrap up", action: "today" }] };
  assert.deepEqual(fromLegacy(s), { goal_hours: 7.5, break_after_min: 60, break_repeat_min: 15, away_reset_min: 10, no_task_after_min: 0,
    timed: [{ at: "09:45", text: "Standup", days: [1, 2, 3, 4, 5] }, { at: "17:00", text: "Wrap up", action: "today" }] });
});

test("missing old values fall back to the defaults", () => {
  assert.deepEqual(fromLegacy({}), defaults());
});

test("fresh lists alerts not yet shown", () => {
  assert.deepEqual(fresh([{ id: "a" }, { id: "b" }], ["a"]).map(a => a.id), ["b"]);
  assert.deepEqual(fresh(undefined, []), []);
});

test("remember keeps the latest ids only", () => {
  const ids = Array.from({ length: 120 }, (_, i) => "x" + i);
  const kept = remember([], ids);
  assert.equal(kept.length, 100);
  assert.equal(kept.at(-1), "x119");
});

test("same compares settings by value", () => {
  assert.equal(same({ a: 1, t: [] }, { a: 1, t: [] }), true);
  assert.equal(same({ a: 1 }, { a: 2 }), false);
  assert.equal(same(null, { a: 1 }), false);
});
