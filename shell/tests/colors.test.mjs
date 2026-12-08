import { test } from "node:test";
import assert from "node:assert/strict";
import { slot, greeting } from "../lib/colors.mjs";

test("slot is stable and in range", () => {
  assert.equal(slot("Terminal: niriban", 6), slot("Terminal: niriban", 6));
  for (const l of ["a", "Slack", "Meeting: x", ""]) assert.ok(slot(l, 6) >= 0 && slot(l, 6) < 6);
});

test("greeting by hour", () => {
  assert.equal(greeting(3), "Working late");
  assert.equal(greeting(9), "Good morning");
  assert.equal(greeting(13), "Good afternoon");
  assert.equal(greeting(20), "Good evening");
});
