import { test } from "node:test";
import assert from "node:assert/strict";
import { promptText, asksDetails, detailsBody } from "../static/lib/prompts.mjs";

const hm = iso => iso.slice(11, 16);

test("each prompt kind reads as one line", () => {
  const cases = [
    [{ kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500, resume: { label: "Ticket OPS-1", task: "OPS-1", sec: 3900 } },
      "You were away 25m (10:00–10:25). Before that: OPS-1 (1h 05m)."],
    [{ kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500 }, "You were away 25m (10:00–10:25)."],
    [{ kind: "eod", open: 1 }, "End of the day: 1 planned item still open."],
    [{ kind: "long", from: "2026-12-10T09:00:00Z", sec: 7500, task: { key: "OPS-1", title: "Ticket OPS-1" } }, "Still on OPS-1? 2h 05m since 09:00."],
    [{ kind: "untasked", from: "2026-12-10T09:00:00Z", sec: 1500 }, "25m on no task since 09:00. Was it one of these?"],
    [{ kind: "drift", count: 3, touched: 1, sec: 10800 }, "Midday check: 3 planned, 1 touched, ~3h 00m left."],
    [{ kind: "defer", count: 4, task: { id: 7, key: "OPS-7", title: "Rotate keys" } }, "Put off 4 days: OPS-7 Rotate keys."],
    [{ kind: "stalled", count: 5, task: { id: 2, title: "Write runbook" } }, "Untouched for 5 days: Write runbook."],
  ];
  for (const [p, want] of cases) assert.equal(promptText(p, hm), want, p.kind);
});

test("Meeting and Drop-in on an absence ask for a title and length first", () => {
  assert.equal(asksDetails({ kind: "away" }, { id: "meeting" }), true);
  assert.equal(asksDetails({ kind: "away" }, { id: "people" }), true);
  assert.equal(asksDetails({ kind: "away" }, { id: "break" }), false);
  assert.equal(asksDetails({ kind: "long" }, { id: "yes" }), false);
});

test("detailsBody sends a title and only a shorter length", () => {
  assert.deepEqual(detailsBody("away:1-2", "meeting", " Design review ", "60", 90),
    { id: "away:1-2", choice: "meeting", note: "Design review", min: 60 });
  assert.deepEqual(detailsBody("away:1-2", "people", "", "90", 90), { id: "away:1-2", choice: "people", note: "", min: 0 });
  assert.deepEqual(detailsBody("away:1-2", "people", "", "abc", 90), { id: "away:1-2", choice: "people", note: "", min: 0 });
});
