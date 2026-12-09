import { test } from "node:test";
import assert from "node:assert/strict";
import { draftArgs, toRows, status, pending, payload, adjust, resultText } from "../lib/worklog.mjs";

const review = {
  date: "2026-12-08", unticketed_sec: 1200, step_sec: 900,
  entries: [
    { key: "OPS-7", summary: "Backups", started: "2026-12-08T09:00:00-06:00", measured_sec: 5880, seconds: 6300, comment: "edited", logged: { id: "50", seconds: 3600, comment: "edited" } },
    { key: "WEB-3", started: "2026-12-08T11:00:00-06:00", measured_sec: 1200, seconds: 900, comment: "Terminal: web" },
    { key: "OPS-9", started: "2026-12-08T12:00:00-06:00", measured_sec: 3600, seconds: 3600, comment: "same", logged: { id: "51", seconds: 3600, comment: "same" } },
    { key: "DOC-1", started: "2026-12-08T13:00:00-06:00", measured_sec: 120, seconds: 0, comment: "" },
    { key: "BAD-1", started: "2026-12-08T13:00:00-06:00", measured_sec: 900, seconds: 900, comment: "", error: "no such ticket" },
  ],
};

test("draftArgs asks for the day as JSON", () => {
  assert.deepEqual(draftArgs("yesterday"), ["worklog", "-json", "-date", "yesterday"]);
});

test("status compares the proposal with what Jira has", () => {
  assert.deepEqual(review.entries.map(status), ["changed", "new", "logged", "empty", "error"]);
  assert.equal(status({ seconds: 0, comment: "", logged: { seconds: 900, comment: "" } }), "remove");
  assert.equal(status({ seconds: 900, comment: " same ", logged: { seconds: 900, comment: "same" } }), "logged");
});

test("toRows includes only what would change Jira", () => {
  assert.deepEqual(toRows(review).map(r => r.include), [true, true, false, false, false]);
});

test("pending and payload post the included changes only", () => {
  const rows = toRows(review);
  rows[1].include = false;
  assert.deepEqual(pending(rows).map(r => r.key), ["OPS-7"]);
  assert.deepEqual(JSON.parse(payload("2026-12-08", rows)), {
    date: "2026-12-08",
    entries: [{ key: "OPS-7", started: "2026-12-08T09:00:00-06:00", seconds: 6300, comment: "edited" }],
  });
});

test("adjust moves to the next step and stops at zero", () => {
  assert.equal(adjust(6300, 1, 900), 7200);
  assert.equal(adjust(1000, -1, 900), 900);
  assert.equal(adjust(900, -1, 900), 0);
  assert.equal(adjust(0, -1, 900), 0);
  assert.equal(adjust(600, 1, 0), 900); // no step known: 15m
});

test("resultText counts actions and lists failures", () => {
  assert.equal(resultText([{ key: "A-1", action: "created" }, { key: "B-1", action: "created" }, { key: "C-1", action: "deleted" }]), "2 logged, 1 removed");
  assert.equal(resultText([{ key: "A-1", action: "updated" }, { key: "B-1", error: "jira: 403 nope" }]), "1 updated · B-1: jira: 403 nope");
  assert.equal(resultText([]), "Nothing to change");
});
