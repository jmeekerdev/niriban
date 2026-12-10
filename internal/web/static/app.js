// niriban web UI: the board and the day editor. All logic lives in the daemon and lib/*.mjs.
import { columns, planPos, moves, dur, review } from "./lib/board.mjs";
import { runs, hhmm, localISO } from "./lib/day.mjs";

const $ = id => document.getElementById(id);
const ui = { board: null, live: null, day: null, dragging: null, editing: null, liveAt: 0, carried: new Set() };

// h builds an element; strings become text nodes, so nothing user-supplied is parsed as HTML.
function h(tag, props = {}, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (v == null || v === false) continue;
    if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (k === "class") el.className = v;
    else if (k === "style") Object.assign(el.style, v);
    else if (k in el && typeof v !== "string") el[k] = v;
    else el.setAttribute(k, v === true ? "" : v);
  }
  el.append(...kids.flat().filter(k => k != null && k !== false));
  return el;
}

async function api(method, path, body) {
  const r = await fetch(path, { method, headers: body ? { "Content-Type": "application/json" } : {},
    body: body ? JSON.stringify(body) : undefined });
  if (!r.ok) throw new Error((await r.text()).trim() || r.statusText);
  return r.status === 204 ? null : r.json();
}

let toastTimer;
function toast(text, error = false) {
  const t = $("toast");
  t.textContent = text;
  t.classList.toggle("error", error);
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, error ? 6000 : 2500);
}

async function act(f) {
  try { return await f(); } catch (e) { toast(e.message, true); }
}

// ---- live state (header) ----

function liveSec(c) { return c.sec + Math.floor((Date.now() - ui.liveAt) / 1000); }

function renderNow() {
  const s = ui.live, el = $("now");
  const c = s?.current;
  el.replaceChildren(...[
    h("span", { class: "dot" + (c ? "" : " idle") }),
    c ? h("span", { class: "label", title: c.label }, c.label) : h("span", {}, "Not tracking"),
    c ? h("span", {}, dur(liveSec(c))) : null,
    c?.manual ? h("button", { class: "btn small", onclick: () => act(() => api("POST", "/api/timer/stop")) }, "Stop timer") : null,
    s ? h("span", { title: "Tracked today" }, "Today " + dur(s.today.tracked_sec)) : null,
  ].filter(Boolean));
}

function connect() {
  const es = new EventSource("/api/state");
  es.onmessage = m => {
    ui.live = JSON.parse(m.data);
    ui.liveAt = Date.now();
    renderNow();
    renderPrompts();
    if (view() !== "day" && !ui.dragging) renderBoard();
  };
}

// ---- prompts (see package nudge): the same questions the shell asks ----

const awayChoices = [["people", "Drop-in / 1:1"], ["meeting", "Meeting"], ["break", "Break"], ["ignore", "Ignore"]];

function renderPrompts() {
  const ps = ui.live?.prompts ?? [];
  $("prompts").replaceChildren(...ps.map(p => p.kind === "away" ? awayPrompt(p) : eodPrompt(p)));
}

function answer(id, choice) {
  return act(async () => { await api("POST", "/api/prompts", { id, choice }); toast("Noted"); });
}

function awayPrompt(p) {
  const before = p.resume ? ` Before that: ${p.resume.task || p.resume.label} (${dur(p.resume.sec)}).` : "";
  return h("div", { class: "prompt" },
    h("span", {}, `You were away ${dur(p.sec)} (${hhmm(p.from)}–${hhmm(p.to)}).${before}`),
    awayChoices.map(([c, label]) => h("button", { class: "btn small", onclick: () => answer(p.id, c) }, label)));
}

function eodPrompt(p) {
  return h("div", { class: "prompt" },
    h("span", {}, `End of the day: ${p.open} planned item${p.open === 1 ? "" : "s"} still open.`),
    h("a", { class: "btn small primary", href: "#review" }, "Review"),
    h("button", { class: "btn small", onclick: () => answer(p.id, "done") }, "Not today"));
}

// ---- board ----

async function loadBoard(refresh = false) {
  const b = await act(() => api("GET", "/api/board" + (refresh ? "?refresh=1" : "")));
  if (b) { ui.board = b; if (!ui.dragging) renderBoard(); }
}

// run performs a drop's requests; the *-by-key steps need the id planning a ticket gave it.
async function run(steps) {
  for (const [method, path, body] of steps) {
    if (method === "done-by-key" || method === "start-by-key") {
      const t = ui.board.tasks.find(t => t.key === path);
      if (t) ui.board = await api("POST", `/api/tasks/${t.id}/${method.split("-")[0]}`);
    } else ui.board = await api(method, path, body);
    if (ui.board.notice) toast(ui.board.notice.text, ui.board.notice.error);
  }
  renderBoard();
}

const colInfo = [
  ["backlog", "Backlog"], ["today", "Today"], ["progress", "In progress"], ["done", "Done"],
];

function renderBoard() {
  if (!ui.board) return;
  if (view() === "review") return renderReview();
  const cols = columns(ui.board, ui.live);
  $("board-view").replaceChildren(...colInfo.map(([id, name]) => column(id, name, cols[id], cols)));
}

function column(id, name, cards, cols) {
  const list = h("ol", { class: "cards" }, cards.length ? cards.map(c => card(c, id)) : h("li", { class: "empty" }, emptyText(id)));
  dropZone(list, id, cards, cols);
  const total = cards.reduce((n, c) => n + c.sec, 0);
  return h("section", { class: "col", "aria-label": name },
    h("header", {}, h("h2", {}, name), h("span", { class: "count" }, String(cards.length)),
      total ? h("span", { class: "total" }, dur(total)) : null),
    id === "backlog" || id === "today" ? addBox(id) : null,
    id === "backlog" && ui.board.jira.error ? h("p", { class: "note" }, "Jira: " + ui.board.jira.error) : null,
    list);
}

function emptyText(id) {
  return { backlog: "Nothing waiting", today: "Drag work here to plan today", progress: "Start a card to work on it", done: "Nothing finished yet today" }[id];
}

function addBox(id) {
  const input = h("input", { type: "text", placeholder: id === "today" ? "Add to today…" : "Add an item…", "aria-label": "New item title" });
  input.addEventListener("keydown", e => {
    if (e.key !== "Enter" || !input.value.trim()) return;
    const title = input.value.trim();
    input.value = "";
    act(async () => { ui.board = await api("POST", "/api/tasks", { title, plan: id === "today" }); renderBoard(); });
  });
  const refresh = ui.board.jira.enabled && id === "backlog"
    ? h("button", { class: "btn", title: "Refresh Jira tickets", onclick: () => loadBoard(true) }, "↻") : null;
  return h("div", { class: "tools" }, input, refresh);
}

function card(c, col) {
  const go = (to, pos) => { const m = moves(c, col, to, pos); if (m) act(() => run(m)); };
  const btn = (text, f, title) => h("button", { class: "btn small", title, onclick: e => { e.stopPropagation(); f(); } }, text);
  const actions = [];
  if (col === "backlog") actions.push(btn("Plan", () => go("today", -1), "Add to today's plan"));
  if (col !== "done" && !c.current) actions.push(btn(c.key && col === "progress" ? "Open" : "Start", () => go("progress"),
    c.key ? "Open the ticket's workspace" : "Start a timer on it"));
  if (c.current && !c.key && ui.live?.current?.manual) actions.push(btn("Stop", () => act(() => api("POST", "/api/timer/stop"))));
  if (col !== "done" && col !== "backlog") actions.push(btn("Done", () => go("done"),
    c.key && ui.board.jira.finish ? "Finish it and move the ticket to Done in Jira" : "Finish it"));
  if (col === "today") actions.push(btn("Unplan", () => go("backlog"), "Back to the backlog"));
  if (col === "done") actions.push(btn("Reopen", () => go("today", -1)));
  if (!c.key && c.id != null && col === "backlog")
    actions.push(btn("Drop", () => act(async () => { ui.board = await api("DELETE", `/api/tasks/${c.id}`); renderBoard(); }), "Remove it"));

  const el = h("li", { class: `card${c.current ? " current" : ""}${c.done ? " done" : ""}`, draggable: "true", tabindex: "0" },
    h("div", { class: "title" }, c.title),
    h("div", { class: "meta" },
      c.key ? (c.url ? h("a", { class: "chip jira", href: c.url, target: "_blank", rel: "noopener", draggable: "false",
        title: `Open ${c.key} in Jira` }, `${c.key} ↗`) : h("span", { class: "chip" }, c.key)) : null,
      c.status ? h("span", {}, c.status) : null,
      c.deferrals ? h("span", { class: "chip warn", title: `Planned on ${c.deferrals} earlier day(s)` }, `carried ${c.deferrals}×`) : null,
      c.sec ? h("span", { class: "time" }, dur(c.sec)) : null),
    h("div", { class: "actions" }, actions));
  el.addEventListener("dragstart", e => {
    ui.dragging = { card: c, from: col };
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", c.title);
    requestAnimationFrame(() => el.classList.add("dragging"));
  });
  el.addEventListener("dragend", () => { ui.dragging = null; renderBoard(); });
  return el;
}

// dropZone shows where a dragged card would land and sends the move on drop.
function dropZone(list, to, cards, cols) {
  let line = null;
  const slotAt = y => {
    const items = [...list.querySelectorAll(".card")];
    const i = items.findIndex(it => { const r = it.getBoundingClientRect(); return y < r.top + r.height / 2; });
    return i < 0 ? items.length : i;
  };
  const clear = () => { line?.remove(); line = null; list.classList.remove("over"); };
  list.addEventListener("dragover", e => {
    const d = ui.dragging;
    if (!d || !moves(d.card, d.from, to, 0)) return;
    e.preventDefault();
    list.classList.add("over");
    if (to !== "today") return;
    const slot = slotAt(e.clientY), items = list.querySelectorAll(".card");
    line ??= h("li", { class: "drop-line", "aria-hidden": "true" });
    slot < items.length ? items[slot].before(line) : list.append(line);
  });
  list.addEventListener("dragleave", e => { if (!list.contains(e.relatedTarget)) clear(); });
  list.addEventListener("drop", e => {
    e.preventDefault();
    const d = ui.dragging, slot = slotAt(e.clientY);
    clear();
    if (!d) return;
    const pos = to === "today" ? planPos(ui.board.plan, cards, slot, d.card.id) : -1;
    const steps = d.from === to && to !== "today" ? [] : moves(d.card, d.from, to, pos);
    ui.dragging = null;
    if (steps?.length) act(() => run(steps));
    else renderBoard();
  });
}

// ---- day ----

const todayStr = () => { const d = new Date(); d.setMinutes(d.getMinutes() - d.getTimezoneOffset()); return d.toISOString().slice(0, 10); };

function shiftDay(day, n) {
  const [y, m, d] = day.split("-").map(Number);
  const t = new Date(Date.UTC(y, m - 1, d + n));
  return t.toISOString().slice(0, 10);
}

async function loadDay(day) {
  const d = await act(() => api("GET", "/api/day?date=" + day));
  if (d) { ui.day = d; ui.editing = null; renderDay(); }
}

// colour picks a stable hue per task or label.
function colour(r) {
  const s = r.task || r.label || "";
  let n = 0;
  for (const ch of s) n = (n * 31 + ch.codePointAt(0)) >>> 0;
  return `hsl(${n % 360} 55% 58%)`;
}

function renderDay() {
  const d = ui.day;
  if (!d) return;
  const rows = runs(d.segments, 120);
  const dateInput = h("input", { type: "date", value: d.day, max: todayStr(), "aria-label": "Day",
    onchange: e => e.target.value && loadDay(e.target.value) });
  const bar = h("div", { class: "daybar" },
    h("button", { class: "btn", title: "Previous day", onclick: () => loadDay(shiftDay(d.day, -1)) }, "←"),
    dateInput,
    h("button", { class: "btn", title: "Next day", disabled: d.day >= todayStr(), onclick: () => loadDay(shiftDay(d.day, 1)) }, "→"),
    d.day !== todayStr() ? h("button", { class: "btn", onclick: () => loadDay(todayStr()) }, "Today") : null,
    h("span", { class: "totals" }, "Tracked ", h("b", {}, dur(d.tracked_sec)), d.meeting_sec ? ["  ·  Meetings ", h("b", {}, dur(d.meeting_sec))] : null));
  const chips = h("div", { class: "chips" }, (d.tasks ?? []).map(t => h("span", { class: "chip" }, `${t.name} ${dur(t.sec)}`)));
  $("day-view").replaceChildren(bar, chips, ...strip(rows), rowList(rows));
}

function strip(rows) {
  const shown = rows.filter(r => r.kind !== "gap");
  if (!shown.length) return [h("p", { class: "empty" }, "Nothing recorded on this day.")];
  const t0 = Date.parse(shown[0].start), t1 = Date.parse(shown.at(-1).end), span = Math.max(t1 - t0, 1);
  const pct = t => ((Date.parse(t) - t0) / span * 100) + "%";
  const blocks = shown.map((r, i) => h("span", {
    class: r.meeting ? "meeting" : "", title: `${hhmm(r.start)}–${hhmm(r.end)}  ${r.label ?? r.labels.join(", ")}`,
    style: { left: pct(r.start), width: `calc(${pct(r.end)} - ${pct(r.start)})`, background: r.kind === "brief" ? "var(--muted)" : colour(r) },
    onclick: () => flashRow(rows.indexOf(shown[i])) }));
  const ticks = [];
  for (let t = new Date(t0); t.getTime() <= t1; t.setHours(t.getHours() + 1, 0, 0, 0))
    if (t.getMinutes() === 0) ticks.push(h("span", { style: { left: pct(t.toISOString()) } }, String(t.getHours())));
  return [h("div", { class: "strip", "aria-hidden": "true" }, blocks), h("div", { class: "hours", "aria-hidden": "true" }, ticks)];
}

function flashRow(i) {
  const el = document.querySelector(`.row[data-i="${i}"]`);
  if (!el) return;
  el.scrollIntoView({ block: "center", behavior: "smooth" });
  el.classList.add("flash");
  setTimeout(() => el.classList.remove("flash"), 1200);
}

function rowList(rows) {
  return h("ol", { class: "rows" }, rows.map((r, i) => {
    const what = r.kind === "gap" ? h("span", { class: "name" }, "Not tracked")
      : r.kind === "brief" ? h("span", { class: "name", title: r.labels.join("\n") }, `${r.count} brief switches: ${r.labels.slice(0, 3).join(", ")}${r.labels.length > 3 ? "…" : ""}`)
      : [h("span", { class: "swatch", style: { background: colour(r) } }), h("span", { class: "name", title: r.label }, r.label),
        r.task ? h("span", { class: "chip" }, r.task) : null,
        r.user ? h("span", { class: "chip" }, r.user) : null,
        r.manual ? h("span", { class: "chip", title: "Entered by hand" }, "manual") : null,
        r.confidence === "low" ? h("span", { class: "chip warn", title: "A guess" }, "?") : null];
    const open = ui.editing === i;
    return h("li", { class: `row ${r.kind}`, "data-i": String(i) },
      h("span", { class: "span" }, `${hhmm(r.start)}–${hhmm(r.end)}`),
      h("span", { class: "len" }, dur(r.sec)),
      h("span", { class: "what" }, what),
      h("button", { class: "btn small", "aria-expanded": String(open), onclick: () => { ui.editing = open ? null : i; renderDay(); } },
        open ? "Close" : r.kind === "gap" ? "Add" : "Edit"),
      open ? editForm(r) : null);
  }));
}

// editForm credits a span by hand; it outranks what was observed, like `niriban track add`.
function editForm(r) {
  const day = ui.day.day;
  const field = (name, props) => h("input", { name, ...props });
  const from = field("from", { type: "time", value: hhmm(r.start), required: true, "aria-label": "From" });
  const to = field("to", { type: "time", value: hhmm(r.end), required: true, "aria-label": "To" });
  const label = field("label", { type: "text", value: r.kind === "run" ? r.label.replace(/^Meeting: /, "") : "", placeholder: "Label", list: "labels", "aria-label": "Label" });
  const task = field("task", { type: "text", value: r.task ?? "", placeholder: "Ticket", list: "keys", "aria-label": "Ticket" });
  const meeting = field("meeting", { type: "checkbox", checked: !!r.meeting });
  const ignore = field("ignore", { type: "checkbox" });
  const save = async e => {
    e.preventDefault();
    await act(async () => {
      await api("POST", "/api/entries", { from: localISO(day, from.value), to: localISO(day, to.value),
        label: label.value, task: task.value, meeting: meeting.checked, ignore: ignore.checked });
      toast("Saved");
      await loadDay(day);
    });
  };
  const keys = new Set([...(ui.board?.tasks ?? []).map(t => t.key), ...(ui.board?.issues ?? []).map(i => i.key)].filter(Boolean));
  const labels = new Set([...(ui.board?.tasks ?? []).filter(t => !t.key).map(t => t.title), ...ui.day.contexts.map(c => c.name)]);
  return h("form", { class: "edit", onsubmit: save },
    from, "–", to, label, task,
    h("label", {}, meeting, "Meeting"), h("label", { title: "Credit nothing for this span" }, ignore, "Ignore"),
    h("button", { class: "btn primary", type: "submit" }, "Save"),
    h("datalist", { id: "keys" }, [...keys].map(k => h("option", { value: k }))),
    h("datalist", { id: "labels" }, [...labels].map(l => h("option", { value: l }))));
}

// ---- end-of-day review ----

function renderReview() {
  const cols = columns(ui.board, ui.live);
  const items = review(cols);
  const row = c => {
    const kept = ui.carried.has(c.id);
    return h("li", { class: "review-row" + (kept ? " kept" : "") },
      h("span", { class: "title" }, c.title),
      c.key && c.url ? h("a", { class: "chip jira", href: c.url, target: "_blank", rel: "noopener", title: `Open ${c.key} in Jira` }, `${c.key} ↗`) : null,
      h("span", { class: "time" }, dur(c.sec)),
      kept ? h("span", { class: "note" }, "carries over to tomorrow") : [
        h("button", { class: "btn small primary", onclick: () => act(() => run(moves(c, "progress", "done"))),
          title: c.key && ui.board.jira.finish ? "Finish it and move the ticket to Done in Jira" : "Finish it" }, "Done"),
        h("button", { class: "btn small", onclick: () => { ui.carried.add(c.id); renderReview(); } }, "Carry over")]);
  };
  const finish = () => act(async () => {
    await api("POST", "/api/prompts", { id: "eod:" + ui.board.day, choice: "done" });
    toast("Review done. Unfinished work carries over to tomorrow");
    location.hash = "#board";
  });
  $("review-view").replaceChildren(
    h("h2", {}, "End of the day"),
    h("p", { class: "note" }, `Tracked today: ${dur(ui.live?.today?.tracked_sec ?? 0)}. Finished: ${cols.done.length}.`),
    items.length ? h("ol", { class: "review" }, items.map(row)) : h("p", {}, "Nothing planned is left open."),
    h("button", { class: "btn primary", onclick: finish }, "Finish review"));
}

// ---- routing ----

function view() { return { "#day": "day", "#review": "review" }[location.hash] ?? "board"; }

function show() {
  const v = view();
  $("board-view").hidden = v !== "board";
  $("day-view").hidden = v !== "day";
  $("review-view").hidden = v !== "review";
  for (const a of document.querySelectorAll("nav a")) {
    if (a.dataset.view === v) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  }
  if (v === "day") loadDay(ui.day?.day ?? todayStr());
  else { renderBoard(); loadBoard(); }
}

window.addEventListener("hashchange", show);
window.addEventListener("focus", () => { if (view() !== "day") loadBoard(); });
setInterval(renderNow, 15000);
setInterval(() => { if (view() !== "day") loadBoard(); }, 60000);
connect();
loadBoard();
show();
