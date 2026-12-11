import { test } from "node:test";
import assert from "node:assert/strict";
import { emptyState, reduce } from "../lib/niri.mjs";
import { detect, fromNiri, niriActiveWindow, fromSway, swayWindows, fromHyprland, hyprActiveWindow, shown, hyprCommand, swayKeyboard, hyprKeyboard } from "../lib/wm.mjs";

test("detect prefers XDG_CURRENT_DESKTOP when its socket is present", () => {
  const env = { XDG_CURRENT_DESKTOP: "Hyprland", NIRI_SOCKET: "/n", HYPRLAND_INSTANCE_SIGNATURE: "sig" };
  assert.equal(detect(k => env[k]), "hyprland");
  assert.equal(detect(k => ({ XDG_CURRENT_DESKTOP: "sway:wlroots", SWAYSOCK: "/s" })[k]), "sway");
});

test("detect falls back to the first socket, then to nothing", () => {
  assert.equal(detect(k => ({ XDG_CURRENT_DESKTOP: "niri", SWAYSOCK: "/s" })[k]), "sway");
  assert.equal(detect(k => ({ NIRI_SOCKET: "/n", SWAYSOCK: "/s" })[k]), "niri");
  assert.equal(detect(() => undefined), "");
});

const nws = (id, idx, output, extra = {}) => ({ id, idx, name: null, output, is_urgent: false, is_active: false, is_focused: false, active_window_id: null, ...extra });
const nwin = (id, workspace_id, extra = {}) => ({ id, title: "t" + id, app_id: "a" + id, workspace_id, is_focused: false, layout: null, ...extra });

function niri() {
  let s = emptyState();
  s = reduce(s, { WorkspacesChanged: { workspaces: [
    nws(1, 1, "eDP-1", { is_active: true, is_focused: true, active_window_id: 10 }),
    nws(2, 2, "eDP-1", { name: "OPS-7", is_urgent: true }),
    nws(3, 1, "DP-1", { is_active: true, active_window_id: 12 }),
  ] } });
  return reduce(s, { WindowsChanged: { windows: [nwin(10, 1, { is_focused: true }), nwin(11, 1), nwin(12, 3)] } });
}

test("fromNiri normalises workspaces on one output", () => {
  assert.deepEqual(fromNiri(niri(), "eDP-1"), [
    { key: 1, idx: 1, label: "1", output: "eDP-1", active: true, focused: true, urgent: false, windows: 2 },
    { key: 2, idx: 2, label: "OPS-7", output: "eDP-1", active: false, focused: false, urgent: true, windows: 0 },
  ]);
});

test("niriActiveWindow is the active window of the output's active workspace", () => {
  assert.deepEqual(niriActiveWindow(niri(), "DP-1"), { appId: "a12", title: "t12" });
  assert.equal(niriActiveWindow(niri(), "HDMI-1"), null);
});

test("swayWindows counts tiled apps in the representation plus floating ones", () => {
  assert.equal(swayWindows("H[foot V[foot firefox]]", 1), 4);
  assert.equal(swayWindows("T[org.gnome.Nautilus]", 0), 1);
  assert.equal(swayWindows(null, 0), 0);
});

test("fromSway keeps this output's workspaces in number order, named ones last", () => {
  const list = [
    { id: 8, num: -1, name: "OPS-1", output: "HEADLESS-1", active: true, focused: true, urgent: false, representation: "H[foot]", floating: 0 },
    { id: 4, num: 2, name: "2", output: "HEADLESS-1", active: false, focused: false, urgent: true, representation: "V[foot foot]", floating: 1 },
    { id: 5, num: 1, name: "1", output: "HEADLESS-2", active: true, focused: false, urgent: false, representation: null, floating: 0 },
  ];
  assert.deepEqual(fromSway(list, "HEADLESS-1"), [
    { key: 4, idx: 1, label: "2", output: "HEADLESS-1", active: false, focused: false, urgent: true, windows: 3 },
    { key: 8, idx: 2, label: "OPS-1", output: "HEADLESS-1", active: true, focused: true, urgent: false, windows: 1 },
  ]);
});

test("fromHyprland drops special workspaces and orders numbered before named", () => {
  const list = [
    { id: -1, name: "OPS-3", output: "DP-1", active: false, focused: false, urgent: false, windows: 1 },
    { id: -98, name: "special:scratch", output: "DP-1", active: false, focused: false, urgent: false, windows: 2 },
    { id: 2, name: "2", output: "DP-1", active: true, focused: true, urgent: false, windows: 0 },
    { id: 1, name: "1", output: "DP-1", active: false, focused: false, urgent: false, windows: 3 },
  ];
  assert.deepEqual(fromHyprland(list, "DP-1").map(w => [w.label, w.idx]), [["1", 1], ["2", 2], ["OPS-3", 3]]);
  assert.equal(fromHyprland(list, "DP-1")[0].key, "1");
});

test("hyprActiveWindow picks the most recently focused window of the workspace", () => {
  const wins = [
    { title: "old", lastIpcObject: { class: "foot", focusHistoryID: 3 } },
    { title: "new", lastIpcObject: { class: "firefox", focusHistoryID: 1 } },
  ];
  assert.deepEqual(hyprActiveWindow(wins), { appId: "firefox", title: "new" });
  assert.equal(hyprActiveWindow([]), null);
});

test("shown hides empty inactive workspaces at the end, keeping the trailing one niri adds", () => {
  const w = (key, active, windows) => ({ key, active, windows });
  assert.deepEqual(shown([w(1, false, 0), w(2, false, 1), w(3, true, 0), w(4, false, 0)]).map(x => x.key), [1, 2, 3]);
});

test("hyprCommand speaks both dispatch syntaxes", () => {
  assert.equal(hyprCommand(false, "exit"), "exit");
  assert.equal(hyprCommand(true, "exit"), "hl.dsp.exit()");
  assert.equal(hyprCommand(false, "cycle", 1), "workspace e+1");
  assert.equal(hyprCommand(true, "cycle", -1), 'hl.dsp.focus({ workspace = "e-1" })');
});

test("swayKeyboard reads the first keyboard's active layout from get_inputs or an input event", () => {
  const inputs = [{ type: "pointer" }, { type: "keyboard", xkb_active_layout_name: "English (US)" }];
  assert.equal(swayKeyboard(JSON.stringify(inputs)), "English (US)");
  assert.equal(swayKeyboard(JSON.stringify({ change: "xkb_layout", input: inputs[1] })), "English (US)");
  assert.equal(swayKeyboard("not json"), "");
});

test("hyprKeyboard reads the main keyboard's keymap from devices or an activelayout event", () => {
  const devices = { keyboards: [{ name: "a", main: false, active_keymap: "German" }, { name: "b", main: true, active_keymap: "French" }] };
  assert.equal(hyprKeyboard(JSON.stringify(devices)), "French");
  assert.equal(hyprKeyboard("at-translated-set-2-keyboard,English (US)"), "English (US)");
  assert.equal(hyprKeyboard(""), "");
});
