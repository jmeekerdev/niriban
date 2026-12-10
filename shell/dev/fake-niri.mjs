// Fake niri IPC server for headless development and the dock/undock test.
// Usage: node dev/fake-niri.mjs <socket> [actions.log]
// Speaks niri's JSON protocol; {"Fake": {...}} requests simulate monitor hotplug.
import net from "node:net";
import fs from "node:fs";

const [sockPath, logPath] = process.argv.slice(2);
const log = a => logPath && fs.appendFileSync(logPath, JSON.stringify(a) + "\n");

const mode = (w, h) => ({ width: w, height: h, refresh_rate: 60000, is_preferred: true });
const output = (name, make, model, serial, x, w, h, scale = 1) => ({
  name, make, model, serial, physical_size: [300, 200], modes: [mode(w, h)], current_mode: 0, vrr_supported: false, vrr_enabled: false,
  logical: { x, y: 0, width: Math.round(w / scale), height: Math.round(h / scale), scale, transform: "Normal" },
});
let outputs = {
  "HEADLESS-1": output("HEADLESS-1", "BOE", "NE135A1M", null, 0, 1920, 1080),
  "HEADLESS-2": output("HEADLESS-2", "Dell Inc.", "U2723QE", "7XK2M", 1920, 2560, 1440),
};
const unplugged = {};

const ws = (id, idx, out, extra = {}) => ({ id, idx, name: null, output: out, is_urgent: false, is_active: false, is_focused: false, active_window_id: null, ...extra });
let workspaces = [
  ws(1, 1, "HEADLESS-1", { is_active: true, is_focused: true }), ws(2, 2, "HEADLESS-1"), ws(3, 3, "HEADLESS-1"),
  ws(4, 1, "HEADLESS-2", { is_active: true }), ws(5, 2, "HEADLESS-2"), ws(6, 3, "HEADLESS-2"),
];
const win = (id, wsId, app_id, title, col, extra = {}) => ({ id, title, app_id, pid: 1000 + id, workspace_id: wsId, is_focused: false, is_floating: false, is_urgent: false,
  layout: { pos_in_scrolling_layout: [col, 1], tile_size: [900, 1000], window_size: [900, 1000], tile_pos_in_workspace_view: null, window_offset_in_tile: [0, 0] }, ...extra });
let windows = [
  win(11, 1, "kitty", "nvim ~/src/niriban/shell/shell.qml", 1, { is_focused: true }),
  win(12, 1, "brave-browser", "OPS-412 Rotate deploy keys - Jira - Brave", 2),
  win(13, 2, "Slack", "Slack | #ops | Acme", 1),
  win(14, 4, "brave-browser", "Pull request #87 · niriban - Brave", 1),
  win(15, 5, "kitty", "claude ~/src/niriban", 1),
  win(16, 5, "kitty", "htop", 2),
];
const original = Object.fromEntries(workspaces.map(w => [w.id, w.output]));

function fixActive() {
  for (const w of workspaces) {
    const wins = windows.filter(x => x.workspace_id === w.id);
    w.active_window_id = wins.find(x => x.is_focused)?.id ?? w.active_window_id ?? wins[0]?.id ?? null;
    if (!wins.some(x => x.id === w.active_window_id)) w.active_window_id = wins[0]?.id ?? null;
  }
  for (const out of Object.keys(outputs)) {
    const list = workspaces.filter(w => w.output === out).sort((a, b) => a.idx - b.idx);
    list.forEach((w, i) => (w.idx = i + 1));
    if (list.length && !list.some(w => w.is_active)) list[0].is_active = true;
  }
}

const streams = new Set();
function broadcast() {
  fixActive();
  for (const s of streams) {
    s.write(JSON.stringify({ WorkspacesChanged: { workspaces } }) + "\n");
    s.write(JSON.stringify({ WindowsChanged: { windows } }) + "\n");
  }
}

function focusWs(id) {
  const t = workspaces.find(w => w.id === id);
  if (!t) return;
  for (const w of workspaces) {
    if (w.output === t.output) w.is_active = w.id === id;
    w.is_focused = w.id === id;
  }
}

function moveWsTo(id, out) {
  const w = workspaces.find(x => x.id === id);
  if (!w || !outputs[out]) return;
  w.output = out;
  w.idx = 1e6;
  w.is_active = false;
}

const actions = {
  FocusWorkspace: a => focusWs(a.reference.Id),
  FocusWorkspaceUp: () => {}, FocusWorkspaceDown: () => {},
  FocusWindow: a => { for (const w of windows) w.is_focused = w.id === a.id; },
  MoveWindowToWorkspace: a => { const w = windows.find(x => x.id === a.window_id); if (w && workspaces.some(x => x.id === a.reference.Id)) w.workspace_id = a.reference.Id; },
  MoveWindowToMonitor: a => { const w = windows.find(x => x.id === a.id); const t = workspaces.find(x => x.output === a.output && x.is_active); if (w && t) w.workspace_id = t.id; },
  MoveWorkspaceToMonitor: a => moveWsTo(a.reference.Id, a.output),
  MoveWorkspaceToIndex: a => { const w = workspaces.find(x => x.id === a.reference.Id); if (w) { w.idx = a.index - 0.5; } },
};

// Like niri: an unplugged monitor's workspaces move to the first remaining one; on replug, untouched ones go back.
const fake = {
  unplug: name => {
    unplugged[name] = outputs[name];
    delete outputs[name];
    const to = Object.keys(outputs)[0];
    for (const w of workspaces.filter(w => w.output === name)) { w.output = to; w.idx = 1e6; w.is_active = false; }
  },
  plug: ({ name, as }) => {
    outputs[as ?? name] = { ...unplugged[name], name: as ?? name };
    delete unplugged[name];
    for (const w of workspaces) if (original[w.id] === name && !w.touched) { w.output = as ?? name; w.idx = 1e6; w.is_active = false; }
  },
  // Every monitor swapped at once (docked while asleep): names[i] takes the i-th output's place and workspaces.
  replace: names => {
    const olds = Object.keys(outputs);
    outputs = Object.fromEntries(names.map((n, i) => [n, { ...outputs[olds[i % olds.length]], name: n }]));
    for (const w of workspaces) w.output = names[Math.max(0, olds.indexOf(w.output)) % names.length];
  },
  touch: id => { workspaces.find(w => w.id === id).touched = true; },
  moveWindow: ({ id, ws }) => { windows.find(x => x.id === id).workspace_id = ws; },
  title: ({ id, title }) => { windows.find(x => x.id === id).title = title; },
  state: () => null,
  clearLog: () => logPath && fs.writeFileSync(logPath, ""),
};

function handle(sock, line) {
  const req = JSON.parse(line);
  if (req === "EventStream") {
    sock.write('{"Ok":"Handled"}\n');
    streams.add(sock);
    sock.on("close", () => streams.delete(sock));
    fixActive();
    sock.write(JSON.stringify({ WorkspacesChanged: { workspaces } }) + "\n");
    sock.write(JSON.stringify({ WindowsChanged: { windows } }) + "\n");
    sock.write(JSON.stringify({ KeyboardLayoutsChanged: { keyboard_layouts: { names: ["English (US)"], current_idx: 0 } } }) + "\n");
    sock.write('{"OverviewOpenedOrClosed":{"is_open":false}}\n{"ConfigLoaded":{"failed":false}}\n');
    return;
  }
  if (req === "Outputs") return sock.write(JSON.stringify({ Ok: { Outputs: outputs } }) + "\n");
  if (req === "Version") return sock.write('{"Ok":{"Version":"fake"}}\n');
  if (req.Action) {
    const [kind] = Object.keys(req.Action);
    log(req.Action);
    actions[kind]?.(req.Action[kind]);
    sock.write('{"Ok":"Handled"}\n');
    broadcast();
    return;
  }
  if (req.Fake) {
    const [kind] = Object.keys(req.Fake);
    fake[kind](req.Fake[kind]);
    sock.write(JSON.stringify({ Ok: { workspaces, windows, outputs: Object.keys(outputs) } }) + "\n");
    broadcast();
    return;
  }
  sock.write('{"Err":"error parsing request"}\n');
}

try { fs.unlinkSync(sockPath); } catch {}
net.createServer(sock => {
  let buf = "";
  sock.on("data", d => {
    buf += d;
    let i;
    while ((i = buf.indexOf("\n")) >= 0) {
      const line = buf.slice(0, i);
      buf = buf.slice(i + 1);
      if (line.trim()) handle(sock, line);
    }
  });
  sock.on("error", () => {});
}).listen(sockPath);
