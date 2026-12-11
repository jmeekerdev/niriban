import { test } from "node:test";
import assert from "node:assert/strict";
import { clockPattern, splitClock, hhmm, snapshot, goal, lockDate, lockedHint } from "../lib/lock.mjs";

test("clockPattern keeps AM/PM in the pattern so Qt counts hours to 12", () => {
  assert.deepEqual(clockPattern({ clock24: false }), { pattern: "h:mm AP", split: true });
  assert.deepEqual(clockPattern({ clock24: true }), { pattern: "HH:mm", split: false });
  assert.deepEqual(clockPattern({ clock24: false, lockSeconds: true }), { pattern: "h:mm:ss AP", split: true });
});

test("clockPattern keeps a custom pattern whole", () => {
  assert.deepEqual(clockPattern({ clock24: false, timeFormat: "hh.mm AP" }), { pattern: "hh.mm AP", split: false });
});

test("splitClock moves AM/PM to a separate, smaller label", () => {
  assert.deepEqual(splitClock("8:03 PM", true), { time: "8:03", suffix: "PM" });
  assert.deepEqual(splitClock("20:03", false), { time: "20:03", suffix: "" });
});

test("hhmm shows a reminder time in the user's clock", () => {
  assert.equal(hhmm("15:05", true), "15:05");
  assert.equal(hhmm("15:05", false), "3:05 PM");
  assert.equal(hhmm("00:30", false), "12:30 AM");
  assert.equal(hhmm("12:00", false), "12:00 PM");
  assert.equal(hhmm("9:00", true), "09:00");
});

const now = 1_000_000_000;

test("snapshot freezes what was credited when the screen locked", () => {
  const cur = { label: "Terminal: niriban", task: "OPS-412", sec: 100 };
  assert.deepEqual(snapshot(cur, 130, null, now, 600), { label: "Terminal: niriban", task: "OPS-412", meeting: false, sec: 130, at: now });
});

test("snapshot falls back to the last item when idle ended it shortly before the lock", () => {
  const last = { label: "Slack: #ops", sec: 300, at: now - 200_000 };
  assert.deepEqual(snapshot(null, 0, last, now, 600), { label: "Slack: #ops", task: "", meeting: false, sec: 300, at: now - 200_000 });
});

test("snapshot ignores a stale last item", () => {
  const last = { label: "Slack: #ops", sec: 300, at: now - 900_000 };
  assert.equal(snapshot(null, 0, last, now, 600), null);
  assert.equal(snapshot(null, 0, null, now, 600), null);
});

test("goal reports progress toward the daily goal", () => {
  assert.deepEqual(goal(3 * 3600, 6), { value: 0.5, left: 3 * 3600 });
  assert.deepEqual(goal(7 * 3600, 6), { value: 7 / 6, left: 0 });
  assert.deepEqual(goal(0, 0), { value: 0, left: 0 });
});

test("lockDate follows the bar's US date order", () => {
  assert.equal(lockDate("us"), "dddd, MMMM d");
  assert.equal(lockDate("short"), "dddd, d MMMM");
  assert.equal(lockDate("off"), "dddd, d MMMM");
});

test("lockedHint tells logind about the lock so niriban stops crediting at once", () => {
  assert.deepEqual(lockedHint("/org/freedesktop/login1/session/_32", true),
    ["gdbus", "call", "--system", "--dest", "org.freedesktop.login1", "--object-path", "/org/freedesktop/login1/session/_32",
      "--method", "org.freedesktop.login1.Session.SetLockedHint", "true"]);
  assert.equal(lockedHint("", false).at(-1), "false");
  assert.equal(lockedHint("", false)[6], "/org/freedesktop/login1/session/auto");
});
