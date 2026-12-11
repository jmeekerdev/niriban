import { test } from "node:test";
import assert from "node:assert/strict";
import { promptView, choiceIcons, asksDetails, answerArgs } from "../lib/nudge.mjs";
import { icons } from "../lib/icons.mjs";

const hm = iso => iso.slice(11, 16);
const away = [{ id: "people", label: "Drop-in / 1:1" }, { id: "meeting", label: "Meeting" }, { id: "break", label: "Break" },
  { id: "ignore", label: "Ignore" }];
const putOff = [{ id: "later", label: "Later" }, { id: "today", label: "Not today" }];

test("an absence asks what it was and offers to resume a ticket", () => {
  const v = promptView({ id: "away:1-2", kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500,
    resume: { label: "Ticket OPS-1", task: "OPS-1", sec: 3900 }, choices: away }, hm);
  assert.equal(v.title, "You were away 25m");
  assert.equal(v.body, "10:00–10:25. What was it?");
  assert.deepEqual(v.choices.map(c => [c.id, c.icon]), [["people", "user"], ["meeting", "video"], ["break", "coffee"], ["ignore", "x"]]);
  assert.deepEqual(v.resume, { text: "Before that: OPS-1 · 1h 05m", key: "OPS-1" });
});

test("resume names ad-hoc work but only tickets can be reopened", () => {
  const v = promptView({ id: "away:1-2", kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500,
    resume: { label: "Write notes", sec: 600 } }, hm);
  assert.deepEqual(v.resume, { text: "Before that: Write notes · 10m", key: "" });
  assert.equal(promptView({ kind: "away", from: "2026-12-10T10:00:00Z", to: "2026-12-10T10:25:00Z", sec: 1500 }, hm).resume, null);
});

test("the end of the day offers the review", () => {
  const v = promptView({ id: "eod:2026-12-10", kind: "eod", open: 1,
    choices: [{ id: "done", label: "Review", open: "review" }, { id: "done", label: "Not today" }] }, hm);
  assert.equal(v.title, "End of the day");
  assert.equal(v.body, "1 planned item is still open.");
  assert.deepEqual(v.choices.map(c => [c.label, c.open ?? "", c.icon]), [["Review", "review", "list"], ["Not today", "", "moon"]]);
});

test("check-ins name the task or the stretch", () => {
  const long = promptView({ kind: "long", from: "2026-12-10T09:00:00Z", sec: 7500, task: { key: "OPS-1", title: "Ticket OPS-1" },
    choices: [{ id: "yes", label: "Yes" }, { id: "fix", label: "No", open: "day", tip: "Opens the day view" }, ...putOff] }, hm);
  assert.deepEqual(long.choices[1], { id: "fix", label: "No", open: "day", tip: "Opens the day view", icon: "sliders" });
  assert.equal(long.title, "Still on OPS-1?");
  assert.equal(long.body, "2h 05m since 09:00.");
  const un = promptView({ kind: "untasked", from: "2026-12-10T09:00:00Z", sec: 1500,
    choices: [{ id: "task:OPS-1", label: "OPS-1" }, { id: "fix", label: "Something else", open: "day" },
      { id: "rule", label: "Make a rule", open: "rules?app_id=firefox" }, ...putOff] }, hm);
  assert.equal(un.title, "25m on no task");
  assert.equal(un.body, "Since 09:00. Was it one of these?");
  assert.deepEqual(un.choices.map(c => c.icon), ["target", "sliders", "sparkle", "clock", "moon"]);
});

test("plan prompts count what is planned, put off or untouched", () => {
  assert.equal(promptView({ kind: "drift", count: 3, touched: 1, sec: 10800 }, hm).body, "3 planned, 1 touched, ~3h 00m left.");
  const d = promptView({ kind: "defer", count: 4, task: { id: 7, key: "OPS-7", title: "Rotate keys" } }, hm);
  assert.equal(d.title, "Put off 4 days");
  assert.equal(d.body, "OPS-7 Rotate keys");
  const s = promptView({ kind: "stalled", count: 5, task: { id: 2, title: "Write runbook" } }, hm);
  assert.equal(s.title, "Untouched for 5 days");
  assert.equal(s.body, "Write runbook");
});

test("every choice icon exists", () => {
  for (const [id, name] of Object.entries(choiceIcons)) assert.ok(name in icons, `${id}: ${name}`);
});

test("Meeting and Drop-in on an absence ask for a title and length first", () => {
  assert.equal(asksDetails({ kind: "away" }, { id: "meeting" }), true);
  assert.equal(asksDetails({ kind: "away" }, { id: "people" }), true);
  assert.equal(asksDetails({ kind: "away" }, { id: "break" }), false);
  assert.equal(asksDetails({ kind: "untasked" }, { id: "ignore" }), false);
});

test("answerArgs adds the title and any shorter length", () => {
  assert.deepEqual(answerArgs("away:1-2", "meeting", " Design review ", 60, 90),
    ["nudge", "answer", "-note", "Design review", "-min", "60", "away:1-2", "meeting"]);
  assert.deepEqual(answerArgs("away:1-2", "meeting", "", 90, 90), ["nudge", "answer", "away:1-2", "meeting"]);
  assert.deepEqual(answerArgs("eod:x", "done"), ["nudge", "answer", "eod:x", "done"]);
});
