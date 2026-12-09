import { test } from "node:test";
import assert from "node:assert/strict";
import { runs, hhmm, localISO } from "../static/lib/day.mjs";

const at = m => new Date(Date.UTC(2027, 0, 4, 9, m)).toISOString();
const seg = (a, b, label, extra = {}) => ({ start: at(a), end: at(b), sec: (b - a) * 60, label, ...extra });

test("runs joins neighbours with the same context and folds brief switches", () => {
  const r = runs([
    seg(0, 10, "Slack"), seg(10, 25, "Slack"),
    seg(25, 26, "A"), seg(26, 27, "B"), seg(27, 28, "A"),
    seg(28, 40, "Jira OPS-1", { task: "OPS-1" }),
    seg(50, 60, "Meeting: sync", { meeting: true }),
  ], 120);
  assert.deepEqual(r.map(x => x.kind + ":" + (x.label ?? "")), ["run:Slack", "brief:", "run:Jira OPS-1", "gap:", "run:Meeting: sync"]);
  assert.equal(r[0].sec, 25 * 60);
  assert.equal(r[1].count, 3); assert.equal(r[1].sec, 180); assert.deepEqual(r[1].labels, ["A", "B"]);
  assert.equal(r[3].start, at(40)); assert.equal(r[3].end, at(50));
  assert.equal(r[4].meeting, true);
});

test("a lone brief segment stays a run", () => {
  const r = runs([seg(0, 10, "X"), seg(10, 11, "Y"), seg(11, 20, "X")], 120);
  assert.deepEqual(r.map(x => x.kind + ":" + x.label), ["run:X", "run:Y", "run:X"]);
});

test("short gaps are not shown", () => {
  const r = runs([seg(0, 10, "X"), { ...seg(10, 20, "Y"), start: new Date(Date.parse(at(10)) + 30000).toISOString() }], 120);
  assert.deepEqual(r.map(x => x.kind), ["run", "run"]);
});

test("time helpers use local time", () => {
  const d = new Date(2027, 0, 4, 9, 5);
  assert.equal(hhmm(d.toISOString()), "09:05");
  assert.equal(localISO("2027-01-04", "09:05"), new Date(2027, 0, 4, 9, 5).toISOString());
});
