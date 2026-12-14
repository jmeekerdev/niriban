import { test } from "node:test";
import assert from "node:assert/strict";
import { dayKey, monthKey, level, byDay, live, total } from "../lib/activity.mjs";

const H = 3600;

test("keys use the local date", () => {
  assert.equal(dayKey(new Date(2026, 2, 5, 23, 59)), "2026-03-05");
  assert.equal(monthKey(new Date(2026, 2, 1)), "2026-03");
});

test("level grows toward the goal and tops out when it is met", () => {
  const at = h => level(h * H, 6);
  assert.deepEqual([at(0), at(1), at(2), at(4), at(6), at(11)], [0, 1, 2, 3, 4, 4]);
  assert.equal(level(59, 6), 0, "under a minute is nothing");
  assert.equal(level(undefined, 6), 0);
  assert.equal(level(3 * H, 0), 2, "without a goal the default one sets the scale");
});

test("byDay indexes a month's days", () => {
  const d = { day: "2026-12-01", tracked_sec: 60 };
  assert.deepEqual(byDay({ month: "2026-12", days: [d] }), { "2026-12-01": d });
  assert.deepEqual(byDay(null), {});
});

test("live shapes the state stream's day like a loaded one", () => {
  const t = n => ({ name: n, sec: 600 });
  const d = live({ day: "2026-12-14", today: { tracked_sec: 900, meeting_sec: 300,
    contexts: ["a", "b", "c", "d"].map(t), tasks: [t("OPS-1"), t("Unassigned")] } });
  assert.equal(d.day, "2026-12-14");
  assert.equal(d.tracked_sec, 900);
  assert.deepEqual(d.contexts.map(c => c.name), ["a", "b", "c"]);
  assert.deepEqual(d.tasks.map(c => c.name), ["OPS-1"]);
  assert.equal(live(null), null);
});

test("total sums a month and counts the days with time", () => {
  const days = { "2026-11-30": { tracked_sec: H }, "2026-12-01": { tracked_sec: 2 * H }, "2026-12-02": { tracked_sec: 0 }, "2026-12-03": { tracked_sec: H } };
  assert.deepEqual(total(days, "2026-12"), { sec: 3 * H, days: 2 });
  assert.deepEqual(total({}, "2026-12"), { sec: 0, days: 0 });
});
