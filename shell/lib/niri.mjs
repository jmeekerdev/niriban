// Pure reducer over niri's IPC event stream, so QML only binds to the resulting state.
import { fromEntries, merge, mapValues } from "./obj.mjs";

export function emptyState() {
  return { workspaces: {}, windows: {}, keyboard: "", keyboardNames: [], overview: false, configFailed: false };
}

const byId = list => fromEntries(list.map(x => [x.id, x]));

function patch(obj, id, change) {
  return obj[id] ? merge(obj, { [id]: merge(obj[id], change) }) : obj;
}

function activate(s, { id, focused }) {
  const target = s.workspaces[id];
  if (!target) return s;
  const workspaces = mapValues(s.workspaces, w => merge(w, {
    is_active: w.output === target.output ? w.id === id : w.is_active,
    is_focused: focused ? w.id === id : w.is_focused,
  }));
  return merge(s, { workspaces });
}

function focusWindow(s, id) {
  return merge(s, { windows: mapValues(s.windows, w => merge(w, { is_focused: w.id === id })) });
}

function upsertWindow(s, w) {
  const next = w.is_focused ? focusWindow(s, w.id) : s;
  return merge(next, { windows: merge(next.windows, { [w.id]: w }) });
}

const handlers = {
  WorkspacesChanged: (s, e) => merge(s, { workspaces: byId(e.workspaces) }),
  WorkspaceActivated: activate,
  WorkspaceUrgencyChanged: (s, e) => merge(s, { workspaces: patch(s.workspaces, e.id, { is_urgent: e.urgent }) }),
  WorkspaceActiveWindowChanged: (s, e) => merge(s, { workspaces: patch(s.workspaces, e.workspace_id, { active_window_id: e.active_window_id }) }),
  WindowsChanged: (s, e) => merge(s, { windows: byId(e.windows) }),
  WindowOpenedOrChanged: (s, e) => upsertWindow(s, e.window),
  WindowClosed: (s, e) => {
    const windows = merge(s.windows);
    delete windows[e.id];
    return merge(s, { windows });
  },
  WindowFocusChanged: (s, e) => focusWindow(s, e.id),
  WindowUrgencyChanged: (s, e) => merge(s, { windows: patch(s.windows, e.id, { is_urgent: e.urgent }) }),
  WindowLayoutsChanged: (s, e) => {
    let windows = s.windows;
    for (const [id, layout] of e.changes) windows = patch(windows, id, { layout });
    return merge(s, { windows });
  },
  KeyboardLayoutsChanged: (s, e) => {
    const { names, current_idx } = e.keyboard_layouts;
    return merge(s, { keyboardNames: names, keyboard: names[current_idx] ?? "" });
  },
  KeyboardLayoutSwitched: (s, e) => merge(s, { keyboard: s.keyboardNames[e.idx] ?? s.keyboard }),
  OverviewOpenedOrClosed: (s, e) => merge(s, { overview: e.is_open }),
  ConfigLoaded: (s, e) => merge(s, { configFailed: e.failed }),
};

// reduce applies one event object such as {"WindowClosed": {"id": 3}}; unknown events return s itself.
export function reduce(s, event) {
  const [kind] = Object.keys(event);
  const h = handlers[kind];
  return h ? h(s, event[kind]) : s;
}

export function workspacesOn(s, output) {
  return Object.values(s.workspaces).filter(w => w.output === output).sort((a, b) => a.idx - b.idx);
}

export function windowsOn(s, workspaceId) {
  return Object.values(s.windows).filter(w => w.workspace_id === workspaceId)
    .sort((a, b) => column(a) - column(b));
}

export function column(w) {
  return w.layout?.pos_in_scrolling_layout?.[0] ?? 1e9;
}

export function focusedWindow(s) {
  return Object.values(s.windows).find(w => w.is_focused) ?? null;
}

export function focusedOutput(s) {
  return Object.values(s.workspaces).find(w => w.is_focused)?.output ?? "";
}
