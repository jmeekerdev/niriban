import { test } from "node:test";
import assert from "node:assert/strict";
import { promptView } from "../lib/nudge.mjs";

const hm = iso => iso.slice(11, 16);

test("an absence asks what it was and offers to resume a ticket", () => {
  const v = promptView({ id: "away:1-2", kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500,
    resume: { label: "Ticket OPS-1", task: "OPS-1", sec: 3900 } }, hm);
  assert.equal(v.title, "You were away 25m");
  assert.equal(v.body, "10:00–10:25. What was it?");
  assert.deepEqual(v.choices.map(c => c.id), ["people", "meeting", "break", "ignore"]);
  assert.deepEqual(v.resume, { text: "Before that: OPS-1 · 1h 05m", key: "OPS-1" });
});

test("resume names ad-hoc work but only tickets can be reopened", () => {
  const v = promptView({ id: "away:1-2", kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500,
    resume: { label: "Write notes", sec: 600 } }, hm);
  assert.deepEqual(v.resume, { text: "Before that: Write notes · 10m", key: "" });
  assert.equal(promptView({ kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500 }, hm).resume, null);
});

test("the end of the day offers the review", () => {
  const v = promptView({ id: "eod:2026-12-10", kind: "eod", open: 1 }, hm);
  assert.equal(v.title, "End of the day");
  assert.equal(v.body, "1 planned item is still open.");
  assert.deepEqual(v.choices.map(c => c.id), ["review", "done"]);
});
