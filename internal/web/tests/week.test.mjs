import { test } from "node:test";
import assert from "node:assert/strict";
import { dayBars, stuck, weekday, shiftWeek } from "../static/lib/week.mjs";

test("dayBars scale each day's parts to the busiest day", () => {
  const bars = dayBars({ days: [
    { day: "2027-01-04", tracked_sec: 3600, meeting_sec: 1800, people_sec: 0 },
    { day: "2027-01-05", tracked_sec: 7200, meeting_sec: 0, people_sec: 600 },
    { day: "2027-01-06", tracked_sec: 0, meeting_sec: 0, people_sec: 0 },
  ] });
  assert.deepEqual(bars[0].parts, [{ kind: "focus", sec: 1800, pct: 25 }, { kind: "meeting", sec: 1800, pct: 25 }]);
  assert.equal(bars[1].focus_sec, 6600);
  assert.deepEqual(bars[1].parts.map(p => p.kind), ["focus", "people"]);
  assert.deepEqual(bars[2].parts, []);
});

test("dayBars leave out weekend days with nothing tracked", () => {
  const bars = dayBars({ days: [
    { day: "2026-12-04", tracked_sec: 60, meeting_sec: 0, people_sec: 0 },
    { day: "2026-12-05", tracked_sec: 0, meeting_sec: 0, people_sec: 0 },
    { day: "2026-12-06", tracked_sec: 60, meeting_sec: 0, people_sec: 0 },
  ] });
  assert.deepEqual(bars.map(b => b.day), ["2026-12-04", "2026-12-06"]);
});

test("stuck lists open cards carried over three or more days, longest first", () => {
  const board = {
    tasks: [{ id: 1, key: "OPS-1", title: "A", url: "u", done: null }, { id: 2, title: "B", done: null },
      { id: 3, title: "C", done: "2027-01-04T09:00:00Z" }, { id: 4, title: "D", done: null }],
    plan: [{ id: 1, deferrals: 3 }, { id: 2, deferrals: 5 }, { id: 3, deferrals: 4 }, { id: 4, deferrals: 2 }],
  };
  assert.deepEqual(stuck(board).map(c => [c.title, c.deferrals]), [["B", 5], ["A", 3]]);
  assert.equal(stuck(board)[1].url, "u");
  assert.deepEqual(stuck(null), []);
});

test("weekday and shiftWeek read dates as local days", () => {
  assert.equal(weekday("2027-01-04"), "Mon 4 Jan");
  assert.equal(shiftWeek("2027-01-04", -1), "2026-12-28");
  assert.equal(shiftWeek("2027-01-04", 1), "2027-01-11");
});
