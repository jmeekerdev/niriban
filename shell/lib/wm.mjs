// Compositor-neutral view of workspaces and windows, so bar modules bind to one shape on niri, sway and Hyprland.
import * as N from "./niri.mjs";
import { merge } from "./obj.mjs";

const sockets = { niri: "NIRI_SOCKET", sway: "SWAYSOCK", hyprland: "HYPRLAND_INSTANCE_SIGNATURE" };

// detect names the running compositor like the daemon does: XDG_CURRENT_DESKTOP first, then the first socket set.
export function detect(getenv) {
  const desktops = (getenv("XDG_CURRENT_DESKTOP") ?? "").toLowerCase().split(":");
  const named = desktops.find(d => sockets[d] && getenv(sockets[d]));
  return named ?? Object.keys(sockets).find(k => getenv(sockets[k])) ?? "";
}

const workspace = (key, idx, label, w) =>
  ({ key, idx, label, output: w.output, active: w.active, focused: w.focused, urgent: w.urgent, windows: w.windows });

export function fromNiri(state, output) {
  return N.workspacesOn(state, output).map(w => workspace(w.id, w.idx, w.name ?? String(w.idx), {
    output: w.output, active: w.is_active, focused: w.is_focused, urgent: w.is_urgent,
    windows: N.windowsOn(state, w.id).length,
  }));
}

export function niriActiveWindow(state, output) {
  const ws = N.workspacesOn(state, output).find(w => w.is_active);
  const win = ws && ws.active_window_id !== null ? state.windows[ws.active_window_id] : null;
  return win ? { appId: win.app_id, title: win.title } : null;
}

// swayWindows counts the app names in a representation such as "H[foot V[foot firefox]]".
export function swayWindows(representation, floating) {
  const apps = (representation ?? "").replace(/[HVTS]\[|\]/g, " ").split(/\s+/).filter(Boolean);
  return apps.length + (floating ?? 0);
}

// Numbered workspaces first in order, then named ones by name; idx is the resulting position.
function ordered(list, num) {
  return list.slice().sort((a, b) => {
    const na = num(a), nb = num(b);
    if (na > 0 && nb > 0) return na - nb;
    if (na > 0 || nb > 0) return na > 0 ? -1 : 1;
    return a.name.localeCompare(b.name);
  });
}

export function fromSway(list, output) {
  return ordered(list.filter(w => w.output === output), w => w.num)
    .map((w, i) => workspace(w.id, i + 1, w.name, merge(w, { windows: swayWindows(w.representation, w.floating) })));
}

export function fromHyprland(list, output) {
  return ordered(list.filter(w => w.output === output && !w.name.startsWith("special:")), w => w.id)
    .map((w, i) => workspace(w.name, i + 1, w.name, w));
}

// hyprActiveWindow picks the window focused most recently (lowest focusHistoryID) among a workspace's windows.
export function hyprActiveWindow(windows) {
  const ipc = w => w.lastIpcObject ?? {};
  const best = windows.slice().sort((a, b) => (ipc(a).focusHistoryID ?? 1e9) - (ipc(b).focusHistoryID ?? 1e9))[0];
  return best ? { appId: ipc(best).class ?? "", title: best.title } : null;
}

// shown drops a trailing empty, inactive workspace (niri always keeps one at the end).
export function shown(list) {
  return list.filter((w, i) => w.active || w.windows > 0 || i < list.length - 1);
}

// hyprCommand builds a dispatch for Hyprland's legacy syntax or its Lua config (0.57+).
export function hyprCommand(lua, action, delta) {
  const rel = delta > 0 ? "e+1" : "e-1";
  switch (action) {
  case "exit": return lua ? "hl.dsp.exit()" : "exit";
  case "cycle": return lua ? `hl.dsp.focus({ workspace = "${rel}" })` : `workspace ${rel}`;
  }
  throw new Error("unknown action " + action);
}

function parse(text) {
  try { return JSON.parse(text); } catch (e) { return null; }
}

// swayKeyboard takes swaymsg's get_inputs reply or an input event and returns the active layout name.
export function swayKeyboard(text) {
  const data = parse(text);
  const inputs = Array.isArray(data) ? data : data?.input ? [data.input] : [];
  return inputs.find(i => i.type === "keyboard" || i.xkb_active_layout_name)?.xkb_active_layout_name ?? "";
}

// hyprKeyboard takes `hyprctl devices -j` output or an activelayout event's "keyboard,layout" data.
export function hyprKeyboard(text) {
  const data = parse(text);
  if (data?.keyboards) return (data.keyboards.find(k => k.main) ?? data.keyboards[0])?.active_keymap ?? "";
  const comma = text.indexOf(",");
  return comma < 0 ? "" : text.slice(comma + 1);
}
