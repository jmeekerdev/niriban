import { test } from "node:test";
import assert from "node:assert/strict";
import { emptyState, reduce, workspacesOn, focusedWindow, focusedOutput } from "../lib/niri.mjs";

const ws = (id, idx, output, extra = {}) => ({ id, idx, name: null, output, is_urgent: false, is_active: false, is_focused: false, active_window_id: null, ...extra });
const win = (id, workspace_id, extra = {}) => ({ id, title: "t" + id, app_id: "a", pid: 1, workspace_id, is_focused: false, is_floating: false, is_urgent: false, layout: { pos_in_scrolling_layout: [1, 1] }, ...extra });

function seeded() {
  let s = emptyState();
  s = reduce(s, { WorkspacesChanged: { workspaces: [ws(1, 1, "eDP-1", { is_active: true, is_focused: true }), ws(2, 2, "eDP-1"), ws(3, 1, "DP-1", { is_active: true })] } });
  s = reduce(s, { WindowsChanged: { windows: [win(10, 1, { is_focused: true }), win(11, 3)] } });
  return s;
}

test("workspaces are grouped per output and sorted by index", () => {
  const s = seeded();
  assert.deepEqual(workspacesOn(s, "eDP-1").map(w => w.id), [1, 2]);
  assert.deepEqual(workspacesOn(s, "DP-1").map(w => w.id), [3]);
  assert.equal(focusedOutput(s), "eDP-1");
});

test("workspace activation moves active and focused flags", () => {
  const s = reduce(seeded(), { WorkspaceActivated: { id: 2, focused: true } });
  assert.equal(s.workspaces[1].is_active, false);
  assert.equal(s.workspaces[2].is_active, true);
  assert.equal(s.workspaces[2].is_focused, true);
  assert.equal(s.workspaces[3].is_active, true, "other outputs keep their active workspace");
  assert.equal(focusedOutput(s), "eDP-1");
});

test("window focus, open and close", () => {
  let s = reduce(seeded(), { WindowFocusChanged: { id: 11 } });
  assert.equal(focusedWindow(s).id, 11);
  assert.equal(s.windows[10].is_focused, false);
  s = reduce(s, { WindowOpenedOrChanged: { window: win(12, 2, { is_focused: true }) } });
  assert.equal(focusedWindow(s).id, 12);
  assert.equal(s.windows[11].is_focused, false);
  s = reduce(s, { WindowClosed: { id: 12 } });
  assert.equal(focusedWindow(s), null);
  s = reduce(s, { WindowFocusChanged: { id: null } });
  assert.equal(focusedWindow(s), null);
});

test("layouts, urgency, keyboard and overview", () => {
  let s = reduce(seeded(), { WindowLayoutsChanged: { changes: [[11, { pos_in_scrolling_layout: [4, 1] }]] } });
  assert.deepEqual(s.windows[11].layout.pos_in_scrolling_layout, [4, 1]);
  s = reduce(s, { WindowUrgencyChanged: { id: 11, urgent: true } });
  s = reduce(s, { WorkspaceUrgencyChanged: { id: 3, urgent: true } });
  assert.equal(s.windows[11].is_urgent && s.workspaces[3].is_urgent, true);
  s = reduce(s, { KeyboardLayoutsChanged: { keyboard_layouts: { names: ["English (US)", "German"], current_idx: 0 } } });
  s = reduce(s, { KeyboardLayoutSwitched: { idx: 1 } });
  assert.equal(s.keyboard, "German");
  s = reduce(s, { OverviewOpenedOrClosed: { is_open: true } });
  assert.equal(s.overview, true);
  s = reduce(s, { WorkspaceActiveWindowChanged: { workspace_id: 3, active_window_id: 11 } });
  assert.equal(s.workspaces[3].active_window_id, 11);
});

test("unknown events leave state unchanged, and reduce is pure", () => {
  const s = seeded();
  assert.equal(reduce(s, { CastsChanged: { casts: [] } }), s);
  const before = JSON.stringify(s);
  reduce(s, { WorkspaceActivated: { id: 2, focused: true } });
  assert.equal(JSON.stringify(s), before);
});
