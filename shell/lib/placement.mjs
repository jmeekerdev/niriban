// Remembers where workspaces and windows live for each monitor setup, and plans niri actions to put them back.
import { fromEntries } from "./obj.mjs";

const enabled = outputs => Object.values(outputs).filter(o => o.logical);

// identities maps connector name → a stable monitor identity (make, model, serial), since docks renumber connectors.
export function identities(outputs) {
  const groups = {};
  for (const o of enabled(outputs)) {
    const base = [o.make, o.model, o.serial].filter(Boolean).join(" ");
    if (!groups[base]) groups[base] = [];
    groups[base].push(o);
  }
  const ids = {};
  for (const [base, list] of Object.entries(groups)) {
    list.sort((a, b) => a.logical.x - b.logical.x || a.logical.y - b.logical.y || a.name.localeCompare(b.name));
    list.forEach((o, i) => { ids[o.name] = list.length > 1 ? `${base} #${i + 1}` : base; });
  }
  return ids;
}

export function signature(outputs) {
  return Object.values(identities(outputs)).sort().join("\n");
}

// gainedOutputs reports whether a monitor appeared between two signatures (a dock, not an undock).
export function gainedOutputs(prevSig, nextSig) {
  const prev = new Set(prevSig.split("\n"));
  return nextSig.split("\n").some(id => id && !prev.has(id));
}

export function snapshot(state, outputs) {
  const ids = identities(outputs);
  const snap = { outputs: {}, workspaces: {}, windows: {}, active: [], focused: null };
  for (const o of enabled(outputs)) {
    const { x, y, scale, transform } = o.logical;
    snap.outputs[ids[o.name]] = { x, y, scale, transform };
  }
  for (const w of Object.values(state.workspaces)) {
    if (!ids[w.output]) continue;
    snap.workspaces[w.id] = { output: ids[w.output], idx: w.idx };
    if (w.is_active) snap.active.push(w.id);
    if (w.is_focused) snap.focused = w.id;
  }
  for (const w of Object.values(state.windows)) {
    const ws = state.workspaces[w.workspace_id];
    if (ws && ids[ws.output]) snap.windows[w.id] = { workspace: w.workspace_id, output: ids[ws.output] };
  }
  return snap;
}

const ref = id => ({ Id: Number(id) });

// planWindows returns niri IPC actions that move workspaces, then windows, back to the snapshot, then restore focus.
export function planWindows(snap, state, outputs) {
  const names = fromEntries(Object.entries(identities(outputs)).map(([n, id]) => [id, n]));
  const where = fromEntries(Object.values(state.workspaces).map(w => [w.id, w.output]));
  const actions = [];

  const moved = [];
  for (const [id, s] of Object.entries(snap.workspaces)) {
    const target = names[s.output];
    if (!target || !(id in where) || where[id] === target) continue;
    actions.push({ MoveWorkspaceToMonitor: { output: target, reference: ref(id) } });
    where[id] = target;
    moved.push(Number(id));
  }
  actions.push(...planOrder(snap, state, names, where, moved));

  for (const w of Object.values(state.windows)) {
    const s = snap.windows[w.id];
    const target = s && names[s.output];
    if (!target) continue;
    if (s.workspace in where) {
      if (w.workspace_id !== s.workspace) actions.push({ MoveWindowToWorkspace: { window_id: w.id, reference: ref(s.workspace), focus: false } });
    } else if (where[w.workspace_id] !== target) {
      actions.push({ MoveWindowToMonitor: { id: w.id, output: target } });
    }
  }

  const live = id => id in where && names[snap.workspaces[id]?.output];
  const refocus = snap.active.filter(id => live(id) && id !== snap.focused && !state.workspaces[id].is_active);
  actions.push(...refocus.map(id => ({ FocusWorkspace: { reference: ref(id) } })));
  if (live(snap.focused) && (refocus.length || !state.workspaces[snap.focused].is_focused)) {
    actions.push({ FocusWorkspace: { reference: ref(snap.focused) } });
  }
  return actions;
}

// planOrder simulates each monitor's workspace list (moved ones land at the end) and fixes the order.
function planOrder(snap, state, names, where, moved) {
  const actions = [];
  for (const target of new Set(Object.values(names))) {
    const list = Object.values(state.workspaces)
      .filter(w => where[w.id] === target && !moved.includes(w.id))
      .sort((a, b) => a.idx - b.idx).map(w => w.id)
      .concat(moved.filter(id => where[id] === target));
    const wanted = Object.entries(snap.workspaces)
      .filter(([id, s]) => names[s.output] === target && list.includes(Number(id)))
      .sort((a, b) => a[1].idx - b[1].idx);
    wanted.forEach(([id], i) => {
      const at = list.indexOf(Number(id));
      if (at === i) return;
      list.splice(at, 1);
      list.splice(i, 0, Number(id));
      actions.push({ MoveWorkspaceToIndex: { index: i + 1, reference: ref(id) } });
    });
  }
  return actions;
}

const transforms = { Normal: "normal", _90: "90", _180: "180", _270: "270", Flipped: "flipped", Flipped90: "flipped-90", Flipped180: "flipped-180", Flipped270: "flipped-270" };

// planOutputs returns `niri msg` argument lists that restore position, scale and rotation.
export function planOutputs(snap, outputs) {
  const ids = identities(outputs);
  const cmds = [];
  for (const o of enabled(outputs).sort((a, b) => a.name.localeCompare(b.name))) {
    const s = snap.outputs[ids[o.name]];
    if (!s) continue;
    const l = o.logical;
    if (l.x !== s.x || l.y !== s.y) cmds.push(["output", o.name, "position", "set", String(s.x), String(s.y)]);
    if (l.scale !== s.scale) cmds.push(["output", o.name, "scale", String(s.scale)]);
    if (l.transform !== s.transform && transforms[s.transform]) cmds.push(["output", o.name, "transform", transforms[s.transform]]);
  }
  return cmds;
}
