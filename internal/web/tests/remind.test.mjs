import { test } from "node:test";
import assert from "node:assert/strict";
import { goal, daysText, toDraft, fromDraft, unseen, notifyWhen, notice, lastOn } from "../static/lib/remind.mjs";

test("goal is progress toward the daily hours and what is left", () => {
  assert.deepEqual(goal(3 * 3600, 6), { frac: 0.5, text: "3h 00m to goal" });
  assert.deepEqual(goal(7 * 3600, 6), { frac: 1, text: "goal met" });
  assert.deepEqual(goal(0, 0), { frac: 0, text: "" });
});

test("days read as words", () => {
  assert.equal(daysText(undefined), "Every day");
  assert.equal(daysText([]), "Every day");
  assert.equal(daysText([1, 2, 3, 4, 5]), "Weekdays");
  assert.equal(daysText([0, 6]), "Weekends");
  assert.equal(daysText([3, 1]), "Mon, Wed");
});

test("a draft round-trips the settings and cleans its rows", () => {
  const s = { goal_hours: 6, break_after_min: 90, break_repeat_min: 20, away_reset_min: 5, no_task_after_min: 45,
    timed: [{ at: "09:45", text: "Standup", days: [1, 2, 3, 4, 5] }, { at: "17:00", text: "Wrap up", action: "today" }] };
  assert.deepEqual(fromDraft(toDraft(s)), { settings: s });
  const d = toDraft(s);
  d.goal_hours = "7.5";
  d.timed.push({ at: "", text: "", days: [] }); // a blank row is dropped
  d.timed[0].text = "  Stand-up ";
  d.timed[1].days = [0, 1, 2, 3, 4, 5, 6];
  const out = fromDraft(d).settings;
  assert.equal(out.goal_hours, 7.5);
  assert.equal(out.timed.length, 2);
  assert.equal(out.timed[0].text, "Stand-up");
  assert.equal(out.timed[1].days, undefined, "every day is stored as no days");
});

test("a draft with a bad row says which", () => {
  const d = toDraft({ goal_hours: 6, break_after_min: 90, break_repeat_min: 20, away_reset_min: 5, no_task_after_min: 45, timed: [] });
  d.timed.push({ at: "9.45", text: "Standup", days: [] });
  assert.match(fromDraft(d).error, /9\.45/);
  d.timed[0] = { at: "09:45", text: "", days: [] };
  assert.match(fromDraft(d).error, /text/);
  d.timed[0] = { at: "09:45", text: "x", days: [] };
  d.goal_hours = "0";
  assert.match(fromDraft(d).error, /goal/);
});

test("unseen keeps the items not yet shown", () => {
  const seen = new Set(["a"]);
  assert.deepEqual(unseen([{ id: "a" }, { id: "b" }], seen).map(x => x.id), ["b"]);
});

test("browser notifications only without the shell, when allowed, and when the page isn't in front", () => {
  assert.equal(notifyWhen({ shell: false, permission: "granted", focused: false }), true);
  assert.equal(notifyWhen({ shell: true, permission: "granted", focused: false }), false);
  assert.equal(notifyWhen({ shell: false, permission: "default", focused: false }), false);
  assert.equal(notifyWhen({ shell: false, permission: "granted", focused: true }), false);
});

test("notices read the same as in the shell", () => {
  assert.deepEqual(notice({ kind: "alert", item: { title: "Time for a break", body: "You've been at it for 90 minutes." } }),
    { title: "Time for a break", body: "You've been at it for 90 minutes." });
  const p = notice({ kind: "prompt", item: { kind: "eod", open: 2 } }, iso => iso);
  assert.equal(p.title, "niriban");
  assert.equal(p.body, "End of the day: 2 planned items still open.");
});

test("lastOn remembers what was credited before going away", () => {
  const cur = { label: "Ticket OPS-1", task: "OPS-1" };
  assert.equal(lastOn(null, { current: cur }, 1000), null, "still working");
  const was = lastOn(null, { current: null }, 2000, { current: cur });
  assert.deepEqual(was, { label: "Ticket OPS-1", at: 2000 });
  assert.equal(lastOn(was, { current: null }, 9000, { current: null }), was, "kept while away");
  assert.equal(lastOn(was, { current: cur }, 9500, { current: null }), null, "cleared on return");
});
