import { test } from "node:test";
import assert from "node:assert/strict";
import { columns, planPos, dur, moves, review, finishTitle, opensWorkspace } from "../static/lib/board.mjs";

const board = {
  day: "2027-01-04",
  tasks: [
    { id: 1, key: "OPS-1", title: "Fix it", url: "u1", done: null },
    { id: 2, title: "Write notes", done: null },
    { id: 3, title: "Idea", done: null },
    { id: 4, key: "OPS-4", title: "Old", done: "2027-01-04T09:00:00Z" },
    { id: 5, title: "Planned later", done: null },
  ],
  plan: [{ id: 2, started: false, deferrals: 0 }, { id: 1, started: false, deferrals: 2 },
    { id: 4, started: true, deferrals: 0 }, { id: 5, started: false, deferrals: 0 }],
  issues: [{ key: "OPS-1", summary: "Fix it", status: "To Do", url: "u1" }, { key: "OPS-9", summary: "New", status: "To Do", url: "u9" }],
};
const state = { current: { label: "Write notes", manual: true }, today: { tasks: [{ name: "OPS-1", sec: 600 }], contexts: [{ name: "Write notes", sec: 120 }] } };

test("columns sort tasks by plan, time and done", () => {
  const c = columns(board, state);
  assert.deepEqual(c.backlog.map(x => x.key || x.title), ["OPS-9", "Idea"]);
  assert.equal(c.backlog[0].id, null);
  assert.deepEqual(c.today.map(x => x.id), [5]);
  assert.deepEqual(c.progress.map(x => x.id), [2, 1]);
  assert.deepEqual(c.done.map(x => x.id), [4]);
  const notes = c.progress[0], fix = c.progress[1];
  assert.equal(notes.sec, 120); assert.equal(notes.current, true);
  assert.equal(fix.sec, 600); assert.equal(fix.deferrals, 2); assert.equal(fix.current, false); assert.equal(fix.url, "u1"); assert.equal(fix.status, "To Do");
  assert.equal(c.backlog[0].status, "To Do");
});

test("columns work without state or jira", () => {
  const c = columns({ ...board, issues: [] }, null);
  assert.deepEqual(c.backlog.map(x => x.title), ["Idea"]);
  assert.deepEqual(c.today.map(x => x.id), [2, 1, 5]);
});

test("planPos maps a column slot to a plan index", () => {
  const plan = [{ id: 2 }, { id: 1 }, { id: 4 }, { id: 5 }];
  const today = [{ id: 5 }];
  assert.equal(planPos(plan, today, 0), 3);  // before task 5
  assert.equal(planPos(plan, today, 1), 4);  // after the last card
  assert.equal(planPos(plan, [], 0), -1);    // empty column: append
  assert.equal(planPos(plan, [{ id: 2 }, { id: 1 }], 1, 2), 0); // dragged card itself is skipped
});

test("moves says what a drop asks of the server", () => {
  const issue = { id: null, key: "OPS-9", title: "New" };
  assert.deepEqual(moves(issue, "backlog", "today", 2), [["POST", "/api/plan", { key: "OPS-9", title: "New", pos: 2 }]]);
  assert.deepEqual(moves(issue, "backlog", "progress"), [["POST", "/api/plan", { key: "OPS-9", title: "New", pos: -1 }], ["start-by-key", "OPS-9"]]);
  assert.deepEqual(moves(issue, "backlog", "done"), [["POST", "/api/plan", { key: "OPS-9", title: "New", pos: -1 }], ["done-by-key", "OPS-9"]]);
  const t = { id: 7, title: "x" };
  assert.deepEqual(moves(t, "backlog", "today", 0), [["POST", "/api/plan", { id: 7, pos: 0 }]]);
  assert.deepEqual(moves(t, "today", "today", 1), [["POST", "/api/plan", { id: 7, pos: 1 }]]);
  assert.deepEqual(moves(t, "today", "progress"), [["POST", "/api/tasks/7/start"]]);
  assert.deepEqual(moves(t, "progress", "done"), [["POST", "/api/tasks/7/done"]]);
  assert.deepEqual(moves(t, "done", "today", 0), [["POST", "/api/tasks/7/reopen"], ["POST", "/api/plan", { id: 7, pos: 0 }]]);
  assert.deepEqual(moves(t, "today", "backlog"), [["DELETE", "/api/plan/7"]]);
  assert.deepEqual(moves(t, "done", "backlog"), [["POST", "/api/tasks/7/reopen"], ["DELETE", "/api/plan/7"]]);
  assert.equal(moves(t, "progress", "today", 0), null);
  assert.equal(moves(t, "progress", "backlog"), null);
});

test("dur matches the shell", () => {
  assert.equal(dur(0), "0m"); assert.equal(dur(30), "<1m"); assert.equal(dur(65 * 60), "1h 05m");
});

test("review lists unfinished planned work, most time first", () => {
  const r = review(columns(board, state));
  assert.deepEqual(r.map(c => c.id), [1, 2, 5]);
});

test("cards carry their source, from the task or the listing", () => {
  const b = { ...board, tasks: [...board.tasks, { id: 6, key: "#fix-gutter", title: "Fix gutter", source: "todo.md", done: null }],
    issues: [...board.issues, { key: "#prune", summary: "Prune", status: "Garden", url: "", source: "todo.md" }] };
  const c = columns(b, null);
  assert.equal(c.backlog.find(x => x.key === "#prune").source, "todo.md");
  assert.equal(c.backlog.find(x => x.key === "#fix-gutter").source, "todo.md");
});

test("finishTitle says where Done goes", () => {
  const sources = [{ name: "Jira", finish: true }, { name: "todo.md", finish: false }];
  assert.equal(finishTitle({ key: "OPS-1", source: "Jira" }, sources), "Finish it and mark it done in Jira");
  assert.equal(finishTitle({ key: "#x", source: "todo.md" }, sources), "Finish it");
  assert.equal(finishTitle({ key: "", source: "" }, sources), "Finish it");
  assert.equal(finishTitle({ key: "OPS-1", source: "Jira" }, undefined), "Finish it");
});

test("only tickets open a workspace; local items run a timer", () => {
  assert.equal(opensWorkspace("OPS-1"), true);
  assert.equal(opensWorkspace("#fix-gutter"), false);
  assert.equal(opensWorkspace(""), false);
});
