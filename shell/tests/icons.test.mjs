import { test } from "node:test";
import assert from "node:assert/strict";
import { icons, icon } from "../lib/icons.mjs";

test("every icon path uses only SVG path syntax", () => {
  for (const [name, i] of Object.entries(icons)) {
    for (const d of [i.d, i.dim ?? ""]) assert.match(d, /^[MmLlHhVvCcSsQqTtAaZz0-9.,\s-]*$/, name);
    assert.ok(i.d.trim().startsWith("M"), name);
  }
});

test("unknown names fall back instead of breaking the bar", () => {
  assert.equal(icon("nope"), icons.info);
});
