import { test } from "node:test";
import assert from "node:assert/strict";
import { leftScreen } from "../lib/pointer.mjs";

const w = 1920, h = 1080;

test("leaving through a side edge means another monitor", () => {
  assert.equal(leftScreen({ x: 1915, y: 500 }, w, h, "top"), true);
  assert.equal(leftScreen({ x: 3, y: 500 }, w, h, "top"), true);
  assert.equal(leftScreen({ x: 900, y: 1078 }, w, h, "top"), true);
});

test("leaving in the middle is something on top, such as a popup", () => {
  assert.equal(leftScreen({ x: 900, y: 500 }, w, h, "top"), false);
});

test("leaving through the bar's edge is onto the bar", () => {
  assert.equal(leftScreen({ x: 900, y: 2 }, w, h, "top"), false);
  assert.equal(leftScreen({ x: 900, y: 1078 }, w, h, "bottom"), false);
  assert.equal(leftScreen({ x: 900, y: 2 }, w, h, "bottom"), true);
});
