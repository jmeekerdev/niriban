import { test } from "node:test";
import assert from "node:assert/strict";
import { dur, clock, pct } from "../lib/format.mjs";

test("dur", () => {
  assert.equal(dur(0), "0m");
  assert.equal(dur(59), "<1m");
  assert.equal(dur(60 * 42), "42m");
  assert.equal(dur(3600 + 5 * 60), "1h 05m");
  assert.equal(dur(10 * 3600), "10h 00m");
});

test("clock and pct", () => {
  assert.equal(clock(65), "1:05");
  assert.equal(clock(3600 + 65), "1:01:05");
  assert.equal(pct(0.456), "46%");
  assert.equal(pct(null), "–");
});
