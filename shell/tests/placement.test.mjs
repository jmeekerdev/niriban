import { test } from "node:test";
import assert from "node:assert/strict";
import { identities, signature, snapshot, planWindows, planOutputs, gainedOutputs } from "../lib/placement.mjs";

const out = (name, model, x, extra = {}) => ({ name, make: "Acme", model, serial: null, logical: { x, y: 0, width: 1920, height: 1080, scale: 1, transform: "Normal" }, modes: [{ width: 1920, height: 1080, refresh_rate: 60000 }], current_mode: 0, ...extra });
const ws = (id, idx, output, extra = {}) => ({ id, idx, name: null, output, is_active: false, is_focused: false, ...extra });
const win = (id, workspace_id, col = 1) => ({ id, workspace_id, app_id: "a", title: "t", is_floating: false, layout: { pos_in_scrolling_layout: [col, 1] } });

const laptop = out("eDP-1", "Panel", 0);
const docked = { "eDP-1": laptop, "DP-3": out("DP-3", "Big", 1920), "DP-4": out("DP-4", "Big", 3840, { serial: "B2" }) };

test("identity uses make/model/serial, not connector names", () => {
  const ids = identities(docked);
  assert.equal(ids["DP-3"], "Acme Big");
  assert.equal(ids["DP-4"], "Acme Big B2");
  const renamed = { "eDP-1": laptop, "DP-7": { ...docked["DP-3"], name: "DP-7" }, "DP-8": { ...docked["DP-4"], name: "DP-8" } };
  assert.equal(signature(renamed), signature(docked), "a dock renumbering connectors is the same setup");
});

test("identical monitors without serials are told apart by position", () => {
  const twins = { a: out("DP-1", "Twin", 1920), b: out("DP-2", "Twin", 3840) };
  const ids = identities(twins);
  assert.notEqual(ids["DP-1"], ids["DP-2"]);
});

test("disabled outputs do not count", () => {
  const off = { ...docked, "DP-4": { ...docked["DP-4"], logical: null } };
  assert.equal(Object.keys(identities(off)).length, 2);
});

test("gainedOutputs is true only when a monitor appears", () => {
  const a = signature({ "eDP-1": laptop });
  const b = signature(docked);
  assert.equal(gainedOutputs(a, b), true);
  assert.equal(gainedOutputs(b, a), false);
});

function dockedState() {
  return {
    workspaces: { 1: ws(1, 1, "eDP-1", { is_active: true }), 2: ws(2, 1, "DP-3", { is_active: true, is_focused: true }), 3: ws(3, 2, "DP-3"), 4: ws(4, 1, "DP-4", { is_active: true }) },
    windows: { 10: win(10, 1), 11: win(11, 2), 12: win(12, 3), 13: win(13, 4) },
  };
}

test("after redock, windows return to their workspaces and workspaces to their monitors", () => {
  const snap = snapshot(dockedState(), docked);
  // Undocked then redocked: niri left workspace 3 on the laptop and the user dragged window 13 to workspace 1.
  const now = dockedState();
  now.workspaces[3] = ws(3, 2, "eDP-1");
  now.workspaces[1] = ws(1, 1, "eDP-1");
  now.windows[13] = win(13, 1, 2);
  const redocked = { "eDP-1": laptop, "DP-5": { ...docked["DP-3"], name: "DP-5" }, "DP-6": { ...docked["DP-4"], name: "DP-6" } };
  now.workspaces[2] = { ...now.workspaces[2], output: "DP-5" };
  now.workspaces[4] = { ...now.workspaces[4], output: "DP-6" };
  const actions = planWindows(snap, now, redocked);
  assert.deepEqual(actions, [
    { MoveWorkspaceToMonitor: { output: "DP-5", reference: { Id: 3 } } },
    { MoveWindowToWorkspace: { window_id: 13, reference: { Id: 4 }, focus: false } },
    { FocusWorkspace: { reference: { Id: 1 } } },
    { FocusWorkspace: { reference: { Id: 2 } } },
  ]);
});

test("nothing to do when everything is in place", () => {
  const snap = snapshot(dockedState(), docked);
  const now = dockedState();
  now.workspaces[2].is_focused = true;
  assert.deepEqual(planWindows(snap, now, docked), []);
});

test("windows opened since the snapshot and closed windows are left alone", () => {
  const snap = snapshot(dockedState(), docked);
  const now = dockedState();
  delete now.windows[12];
  now.windows[20] = win(20, 1);
  assert.deepEqual(planWindows(snap, now, docked), []);
});

test("a window whose workspace is gone goes to its old monitor", () => {
  const snap = snapshot(dockedState(), docked);
  const now = dockedState();
  delete now.workspaces[3];
  now.windows[12] = win(12, 1);
  assert.deepEqual(planWindows(snap, now, docked), [{ MoveWindowToMonitor: { id: 12, output: "DP-3" } }]);
});

test("monitors missing now are skipped", () => {
  const snap = snapshot(dockedState(), docked);
  const now = dockedState();
  now.workspaces[4] = ws(4, 3, "DP-3");
  const partial = { "eDP-1": laptop, "DP-3": docked["DP-3"] };
  assert.deepEqual(planWindows(snap, now, partial), []);
});

test("workspace order on a monitor is restored", () => {
  const snap = snapshot(dockedState(), docked);
  const now = dockedState();
  now.workspaces[2] = ws(2, 2, "DP-3", { is_active: true, is_focused: true });
  now.workspaces[3] = ws(3, 1, "DP-3");
  assert.deepEqual(planWindows(snap, now, docked), [
    { MoveWorkspaceToIndex: { index: 1, reference: { Id: 2 } } },
  ]);
});

test("output layout restore emits niri msg output commands for differences only", () => {
  const snap = snapshot(dockedState(), docked);
  const moved = { ...docked, "DP-3": out("DP-3", "Big", 3840), "DP-4": out("DP-4", "Big", 1920, { serial: "B2", logical: { x: 1920, y: 0, width: 1536, height: 864, scale: 1.25, transform: "Normal" } }) };
  assert.deepEqual(planOutputs(snap, moved), [
    ["output", "DP-3", "position", "set", "1920", "0"],
    ["output", "DP-4", "position", "set", "3840", "0"],
    ["output", "DP-4", "scale", "1"],
  ]);
  assert.deepEqual(planOutputs(snap, docked), []);
});
