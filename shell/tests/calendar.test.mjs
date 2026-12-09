import { test } from "node:test";
import assert from "node:assert/strict";
import { lead, weekdays, timeFormat, dateFormat } from "../lib/calendar.mjs";

test("lead counts blank cells before the 1st", () => {
  const dec2026 = new Date(2026, 11, 1); // a Tuesday
  assert.equal(lead(dec2026, 1), 1);
  assert.equal(lead(dec2026, 0), 2);
  const nov2026 = new Date(2026, 10, 1); // a Sunday
  assert.equal(lead(nov2026, 0), 0);
  assert.equal(lead(nov2026, 1), 6);
});

test("weekdays rotate to the first day", () => {
  assert.deepEqual(weekdays(1), ["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"]);
  assert.deepEqual(weekdays(0), ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"]);
});

test("timeFormat follows 24h and seconds, or a custom pattern", () => {
  assert.equal(timeFormat({ clock24: true, showSeconds: false }), "HH:mm");
  assert.equal(timeFormat({ clock24: false, showSeconds: true }), "h:mm:ss AP");
  assert.equal(timeFormat({ clock24: true, showSeconds: true, timeFormat: "hh.mm" }), "hh.mm");
});

test("dateFormat maps presets and passes custom patterns", () => {
  assert.equal(dateFormat("short"), "ddd d MMM");
  assert.equal(dateFormat("us"), "ddd MMM d");
  assert.equal(dateFormat("iso"), "yyyy-MM-dd");
  assert.equal(dateFormat("off"), "");
  assert.equal(dateFormat("dddd"), "dddd");
  assert.equal(dateFormat(""), "ddd d MMM");
});
