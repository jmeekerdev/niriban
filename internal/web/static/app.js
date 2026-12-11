// niriban web UI: the board, the day editor and the week report. All logic lives in the daemon and lib/*.mjs.
import { columns, planPos, moves, dur, review, finishTitle, opensWorkspace } from "./lib/board.mjs";
import { runs, hhmm, localISO } from "./lib/day.mjs";
import { dayBars, stuck, weekday, shiftWeek } from "./lib/week.mjs";
import { promptText, asksDetails, detailsBody } from "./lib/prompts.mjs";
import { fromWindow, fromQuery, describe, clean, same, moveRule, matchedBy } from "./lib/rules.mjs";
import { goal, daysText, toDraft, fromDraft, unseen, notifyWhen, notice, lastOn } from "./lib/remind.mjs";
import { splitArgs, joinArgs, windowOf, slug, cleanTemplate, sameTemplate, matchText } from "./lib/templates.mjs";

const $ = id => document.getElementById(id);
const ui = { last: null, starting: false, rem: null, board: null, live: null, day: null, week: null, dragging: null, editing: null, picked: null, liveAt: 0, carried: new Set() };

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
  const g = s?.reminders ? goal(s.today.tracked_sec + (c ? liveSec(c) - c.sec : 0), s.reminders.goal_hours) : null;
  const next = s?.upcoming?.[0];
  el.replaceChildren(...[
    h("span", { class: "dot" + (c ? "" : " idle") }),
    c ? h("span", { class: "label", title: c.label }, c.label)
      : h("span", { title: ui.last ? `Last on ${ui.last.label}` : null }, ui.last ? `Away since ${hhmm(ui.last.at)} · last on ${ui.last.label}` : "Not tracking"),
    c ? h("span", {}, dur(liveSec(c))) : null,
    c?.manual ? h("button", { class: "btn small", onclick: () => act(() => api("POST", "/api/timer/stop")) }, "Stop timer")
      : h("button", { class: "btn small", title: "Start a timer, e.g. for a meeting away from the desk", onclick: () => openStarter(!ui.starting) }, "Start timer"),
    s ? h("span", { class: "today", title: g?.text || "Tracked today" }, "Today " + dur(s.today.tracked_sec + (c ? liveSec(c) - c.sec : 0)),
      g ? h("span", { class: "goal" + (g.frac >= 1 ? " met" : ""), role: "progressbar", "aria-label": g.text,
        "aria-valuenow": Math.round(g.frac * 100) }, h("span", { style: { width: `${g.frac * 100}%` } })) : null) : null,
    next ? h("a", { class: "chip next", href: "#reminders", title: "Next reminder" }, `${next.at} ${next.text}`) : null,
    canAsk() ? h("button", { class: "btn small", title: "Show prompts and reminders as browser notifications while this page is in the background",
      onclick: () => Notification.requestPermission().then(() => { renderNow(); if (view() === "reminders") renderReminders(); }) }, "Notify me") : null,
  ].filter(Boolean));
}

// canAsk: offer browser notifications only when nothing else shows prompts (no shell) and the browser hasn't been asked.
const canAsk = () => "Notification" in window && Notification.permission === "default" && ui.live && !ui.live.shell;

function connect() {
  const es = new EventSource("/api/state");
  es.onmessage = m => {
    const next = JSON.parse(m.data);
    ui.last = lastOn(ui.last, next, Date.now(), ui.live);
    ui.live = next;
    ui.liveAt = Date.now();
    renderNow();
    renderPrompts();
    renderAlerts();
    notifyNew();
    syncReminders();
    if (view() !== "day" && !ui.dragging) renderBoard();
  };
}

// ---- start a timer ----

function openStarter(open) {
  ui.starting = open;
  const el = $("starter");
  el.hidden = !open;
  if (!open) return el.replaceChildren();
  const label = h("input", { type: "text", placeholder: "What, e.g. Design review", "aria-label": "Label" });
  const task = h("input", { type: "text", placeholder: "Ticket or task (optional)", "aria-label": "Task", list: "start-tasks", class: "task" });
  const keys = (ui.board?.tasks ?? []).filter(t => t.key && !t.done).map(t => h("option", { value: t.key }, t.title));
  const meeting = h("input", { type: "checkbox", "aria-label": "Meeting" });
  const go = () => act(async () => {
    await api("POST", "/api/timer/start", { label: label.value, task: task.value, meeting: meeting.checked });
    openStarter(false);
    toast("Timer started");
  });
  label.onkeydown = task.onkeydown = e => { if (e.key === "Enter") go(); if (e.key === "Escape") openStarter(false); };
  el.replaceChildren(h("div", { class: "prompt prompt-form" }, h("span", {}, "Start a timer:"), label, task,
    h("datalist", { id: "start-tasks" }, keys), h("label", { class: "check" }, meeting, "Meeting"),
    h("button", { class: "btn small", onclick: () => openStarter(false) }, "Cancel"),
    h("button", { class: "btn small primary", onclick: go }, "Start")));
  label.focus();
}

// ---- reminders that fired (break, no task, timed): shown until dismissed, notified when the shell isn't running ----

const stored = key => new Set(JSON.parse(localStorage.getItem(key) ?? "[]"));
const keep = (key, set) => localStorage.setItem(key, JSON.stringify([...set].slice(-200)));
ui.dismissed = stored("niriban.dismissed");
ui.notified = stored("niriban.notified");

function renderAlerts() {
  const as = unseen(ui.live?.alerts, ui.dismissed);
  const dismiss = id => { ui.dismissed.add(id); keep("niriban.dismissed", ui.dismissed); renderAlerts(); };
  $("alerts").replaceChildren(...as.map(a => h("div", { class: `prompt alert ${a.kind}` },
    h("strong", {}, a.title), h("span", {}, a.body),
    a.action === "today" ? h("button", { class: "btn small primary", onclick: () => { location.hash = "#board"; dismiss(a.id); } }, "Open the board") : null,
    h("button", { class: "btn small", onclick: () => dismiss(a.id) }, "Dismiss"))));
}

function notifyNew() {
  const s = ui.live;
  const items = [...(s.prompts ?? []).map(item => ({ kind: "prompt", item })), ...unseen(s.alerts, ui.dismissed).map(item => ({ kind: "alert", item }))]
    .filter(x => !ui.notified.has(x.item.id));
  if (!items.length) return;
  const on = notifyWhen({ shell: !!s.shell, permission: "Notification" in window ? Notification.permission : "denied", focused: document.hasFocus() });
  for (const x of items) {
    ui.notified.add(x.item.id);
    if (!on) continue;
    const { title, body } = notice(x, hhmm);
    const n = new Notification(title, { body, tag: x.item.id, icon: "/icon.svg" });
    n.onclick = () => { window.focus(); n.close(); };
  }
  keep("niriban.notified", ui.notified);
}

// ---- prompts (see package nudge): the same questions the shell asks, with the answers they carry ----

function renderPrompts() {
  const ps = ui.live?.prompts ?? [];
  if (ui.picked && ps.some(p => p.id === ui.picked.id) && $("prompts").querySelector(".prompt-form")) return; // keep what's typed
  if (ui.picked && !ps.some(p => p.id === ui.picked.id)) ui.picked = null;
  $("prompts").replaceChildren(...ps.map(p => h("div", { class: "prompt" },
    h("span", {}, promptText(p, hhmm)),
    ui.picked?.id === p.id ? detailsForm(p, ui.picked.choice) :
      (p.choices ?? []).map((c, i) => h("button", { class: `btn small${i === 0 ? " primary" : ""}`, title: c.tip,
        onclick: () => asksDetails(p, c) ? pick(p.id, c) : answer(p.id, c) }, c.label)))));
}

function pick(id, choice) {
  ui.picked = choice ? { id, choice } : null;
  $("prompts").replaceChildren(); // the form check above must not keep the old buttons
  renderPrompts();
  $("prompts").querySelector(".prompt-form input")?.focus();
}

// detailsForm asks an absence's title and how many minutes of it to log, from when it began.
function detailsForm(p, c) {
  const full = Math.max(1, Math.round(p.sec / 60));
  const note = h("input", { type: "text", placeholder: c.id === "meeting" ? "Meeting title (optional)" : "Who or what (optional)", "aria-label": "Title" });
  const min = h("input", { type: "number", min: 1, max: full, value: full, "aria-label": "Minutes to log" });
  const send = () => answer(p.id, c, detailsBody(p.id, c.id, note.value, min.value, full));
  note.onkeydown = min.onkeydown = e => { if (e.key === "Enter") send(); if (e.key === "Escape") pick(p.id, null); };
  return h("div", { class: "prompt-form" }, note, min, h("span", { class: "prompt-of" }, `of ${full} min`),
    h("button", { class: "btn small", onclick: () => pick(p.id, null) }, "Back"),
    h("button", { class: "btn small primary", onclick: send }, `Log ${c.label}`));
}

// answer opens the view a choice names, then records it (body adds an absence's title and length); plan answers change the board, so it reloads.
function answer(id, c, body = { id, choice: c.id }) {
  if (c.open) location.hash = "#" + c.open;
  ui.picked = null;
  return act(async () => {
    await api("POST", "/api/prompts", body);
    toast("Noted");
    setTimeout(() => loadBoard(), 600);
  });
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
  if (view() === "week") return renderWeek();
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
    id === "backlog" ? ui.board.sources.filter(s => s.error).map(s => h("p", { class: "note" }, `${s.name}: ${s.error}`)) : null,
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
  const refresh = ui.board.sources.length && id === "backlog"
    ? h("button", { class: "btn", title: "Refresh " + ui.board.sources.map(s => s.name).join(", "), onclick: () => loadBoard(true) }, "↻") : null;
  return h("div", { class: "tools" }, input, refresh);
}

function card(c, col) {
  const go = (to, pos) => { const m = moves(c, col, to, pos); if (m) act(() => run(m)); };
  const btn = (text, f, title) => h("button", { class: "btn small", title, onclick: e => { e.stopPropagation(); f(); } }, text);
  const actions = [];
  if (col === "backlog") actions.push(btn("Plan", () => go("today", -1), "Add to today's plan"));
  const ticket = opensWorkspace(c.key);
  if (col !== "done" && !c.current) actions.push(btn(ticket && col === "progress" ? "Open" : "Start", () => go("progress"),
    ticket ? "Open the ticket's workspace" : "Start a timer on it"));
  if (c.current && !ticket && ui.live?.current?.manual) actions.push(btn("Stop", () => act(() => api("POST", "/api/timer/stop"))));
  if (col !== "done" && col !== "backlog") actions.push(btn("Done", () => go("done"), finishTitle(c, ui.board.sources)));
  if (col === "today") actions.push(btn("Unplan", () => go("backlog"), "Back to the backlog"));
  if (col === "done") actions.push(btn("Reopen", () => go("today", -1)));
  if (!c.key && c.id != null && col === "backlog")
    actions.push(btn("Drop", () => act(async () => { ui.board = await api("DELETE", `/api/tasks/${c.id}`); renderBoard(); }), "Remove it"));

  const el = h("li", { class: `card${c.current ? " current" : ""}${c.done ? " done" : ""}`, draggable: "true", tabindex: "0" },
    h("div", { class: "title" }, c.title),
    h("div", { class: "meta" },
      c.key ? (c.url ? h("a", { class: "chip jira", href: c.url, target: "_blank", rel: "noopener", draggable: "false",
        title: `Open ${c.key} in ${c.source || "its source"}` }, `${c.key} ↗`) : h("span", { class: "chip", title: c.source ? `From ${c.source}` : "" }, c.key)) : null,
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
    h("a", { class: "btn", href: "#week/" + d.day }, "Week"),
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
      h("span", { class: "tools" },
        r.seen && !r.manual ? h("button", { class: "btn small", title: "Make a rule for this window",
          onclick: () => newRuleFrom(r.seen, r.user ? r.label.replace(` (${r.user})`, "") : r.label) }, "Rule…") : null,
        h("button", { class: "btn small", "aria-expanded": String(open), onclick: () => { ui.editing = open ? null : i; renderDay(); } },
          open ? "Close" : r.kind === "gap" ? "Add" : "Edit")),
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

// ---- week ----

async function loadWeek(day) {
  const w = await act(() => api("GET", "/api/week?date=" + day));
  if (w) { ui.week = w; renderWeek(); }
}

const parts = { focus: "Focus", meeting: "Meetings", people: "Drop-ins / 1:1s" };

function renderWeek() {
  const w = ui.week;
  if (!w) return;
  const next = shiftWeek(w.from, 1);
  const total = (name, sec) => [h("span", { class: "sep" }, " · "), name + " ", h("b", {}, dur(sec))];
  const bar = h("div", { class: "daybar" },
    h("button", { class: "btn", title: "Previous week", onclick: () => loadWeek(shiftWeek(w.from, -1)) }, "←"),
    h("h2", { class: "week-title" }, "Week of " + weekday(w.from)),
    h("button", { class: "btn", title: "Next week", disabled: next > todayStr(), onclick: () => loadWeek(next) }, "→"),
    next <= todayStr() ? h("button", { class: "btn", onclick: () => loadWeek(todayStr()) }, "This week") : null,
    h("span", { class: "totals" }, "Tracked ", h("b", {}, dur(w.tracked_sec)),
      total("Focus", w.focus_sec), total("Meetings", w.meeting_sec), w.people_sec ? total("Drop-ins", w.people_sec) : null));
  const day = d => h("li", { class: "week-day" },
    h("a", { href: "#day/" + d.day, title: "Open this day" }, weekday(d.day)),
    h("div", { class: "wbar", role: "img", "aria-label": d.parts.map(p => `${parts[p.kind]} ${dur(p.sec)}`).join(", ") || "Nothing tracked" },
      d.parts.map(p => h("span", { class: p.kind, style: { width: p.pct + "%" }, title: `${parts[p.kind]}: ${dur(p.sec)}` }))),
    h("span", { class: "time" }, d.tracked_sec ? dur(d.tracked_sec) : "—"));
  const legend = h("div", { class: "legend" }, Object.entries(parts).map(([k, name]) => h("span", {}, h("i", { class: k }), name)));
  const top = Math.max(1, ...(w.tasks ?? []).map(t => t.sec));
  const task = t => h("li", { class: "week-task" }, h("span", { class: "name" }, t.name),
    h("div", { class: "tbar" }, h("span", { style: { width: t.sec / top * 100 + "%" } })), h("span", { class: "time" }, dur(t.sec)));
  const stuckCards = stuck(ui.board);
  const card = c => h("li", { class: "review-row" }, h("span", { class: "title" }, c.title),
    c.key && c.url ? h("a", { class: "chip jira", href: c.url, target: "_blank", rel: "noopener", title: `Open ${c.key} in ${c.source || "its source"}` }, `${c.key} ↗`) : null,
    h("span", { class: "chip warn" }, `carried ${c.deferrals}×`));
  $("week-view").replaceChildren(bar,
    h("ol", { class: "week-days" }, dayBars(w).map(day)), legend,
    h("h3", {}, "Time by task"),
    w.tasks?.length ? h("ol", { class: "week-tasks" }, w.tasks.map(task)) : h("p", { class: "empty" }, "Nothing tracked this week."),
    ...(stuckCards.length ? [h("h3", {}, "Keeps getting carried over"),
      h("p", { class: "note" }, "Planned today and on three or more earlier days. Block time for it, split it, or drop it."),
      h("ol", { class: "review" }, stuckCards.map(card))] : []));
}

// ---- end-of-day review ----

function renderReview() {
  const cols = columns(ui.board, ui.live);
  const items = review(cols);
  const row = c => {
    const kept = ui.carried.has(c.id);
    return h("li", { class: "review-row" + (kept ? " kept" : "") },
      h("span", { class: "title" }, c.title),
      c.key && c.url ? h("a", { class: "chip jira", href: c.url, target: "_blank", rel: "noopener", title: `Open ${c.key} in ${c.source || "its source"}` }, `${c.key} ↗`) : null,
      h("span", { class: "time" }, dur(c.sec)),
      kept ? h("span", { class: "note" }, "carries over to tomorrow") : [
        h("button", { class: "btn small primary", onclick: () => act(() => run(moves(c, "progress", "done"))),
          title: finishTitle(c, ui.board.sources) }, "Done"),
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

// ---- rules: relabel or ignore windows, previewed against the last week before saving ----

async function loadRules() {
  const r = await act(() => api("GET", "/api/rules"));
  if (r) { ui.rules = { saved: r, draft: r.rules.map(clean), editing: null, preview: null, error: "" }; renderRules(); previewSoon(); }
  return r;
}

let previewTimer;
function previewSoon() {
  clearTimeout(previewTimer);
  previewTimer = setTimeout(async () => {
    const R = ui.rules;
    try {
      R.preview = await api("POST", "/api/rules/preview", { rules: R.draft.map(clean) });
      R.error = "";
    } catch (e) { R.error = e.message; }
    renderPreview();
  }, 300);
}

const dirty = () => ui.rules && !same(ui.rules.draft, ui.rules.saved.rules);

function changeRules(f) {
  f(ui.rules);
  renderRules();
  previewSoon();
}

// newRuleFrom drafts a rule from a window the day view shows, then opens it in the editor.
async function newRuleFrom(seen, label) {
  if (!ui.rules && !(await loadRules())) return;
  changeRules(R => { R.draft.push(fromWindow(seen, label)); R.editing = R.draft.length - 1; });
  location.hash = "#rules";
}

// draftFromLink adds the rule a check-in asked for, then drops the query so a reload doesn't add it again.
async function draftFromLink(query) {
  history.replaceState(null, "", "#rules");
  const r = fromQuery(query);
  if (!r || (!ui.rules && !(await loadRules()))) return show();
  changeRules(R => { R.draft.push(r); R.editing = R.draft.length - 1; });
  show();
}

async function saveRules() {
  const r = await act(() => api("PUT", "/api/rules", { rules: ui.rules.draft.map(clean) }));
  if (!r) return;
  Object.assign(ui.rules, { saved: r, draft: r.rules.map(clean), editing: null });
  toast("Saved. Every view now uses these rules");
  renderRules();
  previewSoon();
}

function where(w) {
  return [h("span", { class: "where" }, w.url || w.app_id), w.title ? h("span", { class: "title", title: w.title }, w.title) : null];
}

const said = l => l.ignore ? "ignored" : [l.label, l.task && `[${l.task}]`].filter(Boolean).join(" ");

function windowRow(w, button) {
  const changed = said(w.before) !== said(w.after);
  return h("li", { class: "win" },
    h("span", { class: "len" }, dur(w.sec)),
    h("span", { class: "what" }, where(w)),
    h("span", { class: "now-label" }, changed ? [h("s", {}, said(w.before)), " → ", h("b", {}, said(w.after))] : said(w.after)),
    button ?? h("span"));
}

function renderRules() {
  const R = ui.rules;
  if (!R) return;
  const bar = h("div", { class: "daybar" },
    h("h2", { class: "week-title" }, "Rules"),
    h("span", { class: "totals" },
      h("button", { class: "btn", id: "rules-discard", hidden: !dirty(), onclick: () => changeRules(R => { R.draft = R.saved.rules.map(clean); R.editing = null; }) }, "Discard changes"),
      " ",
      h("button", { class: "btn primary", id: "rules-save", disabled: !dirty(), onclick: saveRules }, "Save")));
  const fixed = R.saved.fixed.length ? [h("h3", {}, "From config.toml"),
    h("ol", { class: "rule-list fixed" }, R.saved.fixed.map(r => h("li", { class: "rule" }, h("code", {}, describe(r)), h("span", { class: "chip" }, "read-only"))))] : [];
  const rule = (r, i) => {
    const open = R.editing === i;
    return h("li", { class: "rule" + (open ? " open" : "") },
      h("code", { "data-desc": String(i) }, describe(r)),
      h("span", { class: "stat", "data-stat": String(i) }),
      h("span", { class: "tools" },
        h("button", { class: "btn small", title: "Move up", "aria-label": "Move up", disabled: i === 0, onclick: () => changeRules(R => { R.draft = moveRule(R.draft, i, i - 1); R.editing = null; }) }, "↑"),
        h("button", { class: "btn small", title: "Move down", "aria-label": "Move down", disabled: i === R.draft.length - 1, onclick: () => changeRules(R => { R.draft = moveRule(R.draft, i, i + 1); R.editing = null; }) }, "↓"),
        h("button", { class: "btn small", "aria-expanded": String(open), onclick: () => changeRules(R => { R.editing = open ? null : i; }) }, open ? "Close" : "Edit"),
        h("button", { class: "btn small", onclick: () => changeRules(R => { R.draft.splice(i, 1); R.editing = null; }) }, "Delete")),
      open ? ruleForm(r, i) : null);
  };
  $("rules-view").replaceChildren(bar,
    h("p", { class: "note" }, "Rules relabel windows and tabs, give them a ticket, or ignore them. Each pattern is a regular expression and every pattern you fill in must match. The first matching rule wins, and $1 in a label is the first ( ) group. Changes show against the last 7 days before you save. Saved in ", h("code", {}, R.saved.file), "."),
    ...fixed,
    h("h3", {}, "Your rules"),
    R.draft.length ? h("ol", { class: "rule-list" }, R.draft.map(rule)) : h("p", { class: "empty" }, "No rules yet. Add one, or start from a window below."),
    h("button", { class: "btn", onclick: () => changeRules(R => { R.draft.push(clean({})); R.editing = R.draft.length - 1; }) }, "Add rule"),
    h("p", { class: "error", id: "rules-error", role: "alert" }),
    h("div", { id: "rules-changes" }),
    h("h3", {}, "Windows in the last 7 days"),
    h("ol", { class: "wins", id: "rules-windows" }));
  renderPreview();
}

// ruleForm edits a draft rule in place; the preview fills in around it, so typing keeps focus.
function ruleForm(r, i) {
  const set = (k, v) => { ui.rules.draft[i][k] = v; previewSoon(); renderPreview(); };
  const field = (k, label, hint) => h("label", { class: "field" }, label,
    h("input", { type: "text", value: r[k], placeholder: hint, spellcheck: false, disabled: r.ignore && (k === "label" || k === "task"),
      "data-field": k, oninput: e => set(k, e.target.value) }));
  return h("div", { class: "rule-form" },
    h("div", { class: "grid" },
      field("app_id", "App id", "^org\\.gnome\\.Nautilus$"), field("url", "URL", "^https://wiki\\.corp/(\\w+)/"), field("title", "Title", "Runbook"),
      field("label", "Label", "Wiki: $1"), field("task", "Ticket", "OPS-12"),
      h("label", { class: "check" }, h("input", { type: "checkbox", checked: r.ignore, onchange: e => {
        r.ignore = e.target.checked;
        for (const k of ["label", "task"]) document.querySelector(`.rule-form [data-field=${k}]`).disabled = r.ignore;
        set("ignore", r.ignore);
      } }), "Ignore: credit nothing (private things, personal browsing)")),
    h("h4", {}, "Windows this rule decides"),
    h("ol", { class: "wins", id: "rule-matches" }));
}

function renderPreview() {
  const R = ui.rules;
  if (!R || view() !== "rules") return;
  $("rules-save").disabled = !dirty();
  $("rules-discard").hidden = !dirty();
  $("rules-error").textContent = R.error;
  R.draft.forEach((r, i) => {
    const d = document.querySelector(`[data-desc="${i}"]`);
    if (d) d.textContent = describe(r);
    const s = document.querySelector(`[data-stat="${i}"]`), t = R.preview?.totals?.[i];
    if (s) s.textContent = t ? (t.windows ? `${t.windows} window${t.windows === 1 ? "" : "s"} · ${dur(t.sec)}` : "matches nothing") : "";
  });
  const ws = R.preview?.windows ?? [];
  const m = $("rule-matches");
  if (m) {
    const mine = matchedBy(ws, R.editing);
    m.replaceChildren(...(mine.length ? mine.slice(0, 50).map(w => windowRow(w)) : [h("li", { class: "empty" }, "Nothing in the last 7 days. Earlier rules may match first.")]));
  }
  const changed = ws.filter(w => said(w.before) !== said(w.after));
  $("rules-changes").replaceChildren(...(changed.length ? [h("h3", {}, `Saving changes ${changed.length} window${changed.length === 1 ? "" : "s"}`),
    h("ol", { class: "wins" }, changed.slice(0, 50).map(w => windowRow(w)))] : []));
  $("rules-windows").replaceChildren(...(ws.length ? ws.slice(0, 60).map(w => windowRow(w,
    h("button", { class: "btn small", onclick: () => newRuleFrom(w, w.after.label) }, "Make a rule")))
    : [h("li", { class: "empty" }, R.preview ? "No windows recorded in the last 7 days." : "Loading…")]));
}

// ---- templates: what a ticket's workspace opens, previewed for a sample key ----

async function loadTemplates() {
  const list = await act(() => api("GET", "/api/templates"));
  if (!list) return;
  ui.tpl = { list, sel: null, draft: null, base: null, key: "", preview: null, error: "" };
  selectTemplate(list.templates[0]?.id ?? null, true);
}

const draftOf = t => ({ id: t.id, name: t.name, description: t.description ?? "", projects: (t.projects ?? []).join(", "),
  key_regex: t.key_regex ?? "", lines: t.launch.map(joinArgs), idAuto: !t.id });

// parsed turns the draft's command lines into argv lists, noting the lines that don't parse.
function parsed(d) {
  const errors = [], launch = [];
  d.lines.forEach((l, i) => {
    try { const a = splitArgs(l); if (a.length) launch.push(a); errors[i] = ""; } catch (e) { errors[i] = e.message; }
  });
  return { template: cleanTemplate({ ...d, launch }), errors };
}

const tplDirty = () => !!ui.tpl?.draft && !sameTemplate(parsed(ui.tpl.draft).template, parsed(ui.tpl.base).template);

// selectTemplate opens a saved template (by id), a new one (""), or nothing (null) in the editor.
function selectTemplate(id, force = false) {
  const T = ui.tpl;
  if (!force && tplDirty() && !confirm("Discard your changes to this template?")) return;
  const t = id === "" ? { id: "", name: "", launch: T.list.default } : T.list.templates.find(t => t.id === id);
  T.sel = t ? id : null;
  T.draft = t ? draftOf(t) : null;
  T.base = t ? draftOf(t) : null;
  T.preview = null;
  renderTemplates();
  tplPreviewSoon();
}

let tplTimer;
function tplPreviewSoon() {
  clearTimeout(tplTimer);
  tplTimer = setTimeout(async () => {
    const T = ui.tpl;
    if (!T?.draft) return;
    try {
      T.preview = await api("POST", "/api/templates/preview", { was: T.sel || "", key: sampleKey(), template: parsed(T.draft).template });
    } catch (e) { T.preview = { commands: [], error: e.message }; }
    renderTplPreview();
  }, 250);
}

function sampleKey() {
  const T = ui.tpl;
  return (T.key || `${parsed(T.draft).template.projects[0] ?? "OPS"}-1`).trim().toUpperCase();
}

async function saveTemplate() {
  const T = ui.tpl, { template, errors } = parsed(T.draft);
  if (errors.some(Boolean)) return toast("Fix the command lines marked in red first", true);
  const list = await act(() => api("POST", "/api/templates", { was: T.sel || "", template }));
  if (!list) return;
  T.list = list;
  toast(`Saved ${template.id}.toml`);
  selectTemplate(template.id, true);
}

async function deleteTemplate() {
  const T = ui.tpl;
  if (!confirm(`Delete the template "${T.base.name}"?`)) return;
  const list = await act(() => api("DELETE", `/api/templates/${encodeURIComponent(T.sel)}`));
  if (!list) return;
  T.list = list;
  toast("Deleted");
  selectTemplate(list.templates[0]?.id ?? null, true);
}

async function openWithTemplate() {
  const key = sampleKey();
  if (await act(() => api("POST", `/api/templates/${encodeURIComponent(ui.tpl.sel)}/open`, { key }))) return;
  toast(`Opening ${key} with ${ui.tpl.sel}…`);
}

function renderTemplates() {
  const T = ui.tpl;
  if (!T) return;
  const item = t => h("li", {}, h("button", { class: "tpl-item" + (T.sel === t.id ? " sel" : ""), "aria-current": T.sel === t.id ? "true" : null,
    onclick: () => selectTemplate(t.id) }, h("b", {}, t.name), h("span", { class: "sub" }, matchText(t))));
  const aside = h("aside", { class: "tpl-list" },
    h("ol", {}, T.list.templates.map(item),
      T.sel === "" ? h("li", {}, h("button", { class: "tpl-item sel", "aria-current": "true" }, h("b", {}, "New template"))) : null),
    h("button", { class: "btn", onclick: () => selectTemplate("") }, "New template"),
    h("div", { class: "tpl-default" }, h("h4", {}, "Otherwise: jira.launch"),
      h("p", { class: "note" }, "Tickets no template claims open this list from config.toml."),
      h("ol", { class: "cmds" }, T.list.default.map(a => h("li", {}, h("code", {}, joinArgs(a)))))));
  $("templates-view").replaceChildren(
    h("div", { class: "daybar" }, h("h2", { class: "week-title" }, "Templates")),
    h("p", { class: "note" }, "A template is what opening a ticket's workspace runs, one command per window, left to right. A ticket uses the template whose key pattern matches it, else one listing its project, else jira.launch. Saved in ", h("code", {}, T.list.dir), "."),
    ...(T.list.error ? [h("p", { class: "error" }, "Some files could not be read: " + T.list.error)] : []),
    h("div", { class: "tpl" }, aside, T.draft ? tplForm() : h("p", { class: "empty" }, "No templates yet. Make one with New template; it starts from jira.launch.")));
  renderTplPreview();
}

// tplForm edits the draft in place; only the preview redraws while typing, so focus stays put.
function tplForm() {
  const T = ui.tpl, d = T.draft;
  const typed = () => { tplPreviewSoon(); renderTplPreview(); };
  const field = (k, label, hint, extra = {}) => h("label", { class: "field" }, label,
    h("input", { type: "text", value: d[k], placeholder: hint, spellcheck: false, "data-tpl": k, ...extra,
      oninput: e => {
        d[k] = e.target.value;
        if (k === "id") d.idAuto = false;
        if (k === "name" && d.idAuto) { d.id = slug(d.name); document.querySelector("[data-tpl=id]").value = d.id; }
        typed();
      } }));
  const lines = () => { renderTemplates(); tplPreviewSoon(); };
  const row = (l, i) => h("li", { class: "cmd" },
    h("input", { type: "text", value: l, spellcheck: false, "aria-label": `Command ${i + 1}`, "data-line": String(i),
      oninput: e => { d.lines[i] = e.target.value; typed(); } }),
    h("span", { class: "tools" },
      h("button", { class: "btn small", title: "Move left", "aria-label": "Move left", disabled: i === 0, onclick: () => { d.lines = moveRule(d.lines, i, i - 1); lines(); } }, "↑"),
      h("button", { class: "btn small", title: "Move right", "aria-label": "Move right", disabled: i === d.lines.length - 1, onclick: () => { d.lines = moveRule(d.lines, i, i + 1); lines(); } }, "↓"),
      h("button", { class: "btn small", onclick: () => { d.lines.splice(i, 1); lines(); } }, "Remove")),
    h("span", { class: "error", "data-line-error": String(i) }));
  return h("div", { class: "tpl-edit" },
    h("div", { class: "grid" },
      field("name", "Name", "DB maintenance"), field("id", "File name", "db-maintenance"),
      field("description", "Description", "Runbook, SSH to the host, notes"),
      field("projects", "Projects", "OPS, INFRA"), field("key_regex", "Key pattern", "^OPS-(1|2)\\d+$")),
    h("h4", {}, "Windows, left to right"),
    h("p", { class: "note" }, "One command per window, written as in a shell (quotes work; nothing is expanded). Placeholders: ",
      h("code", {}, "{key}"), " ", h("code", {}, "{url}"), " ", h("code", {}, "{dir}"), " ", h("code", {}, "{ai_user}"),
      ". A command using {ai_user} is skipped when jira.ai_user is unset."),
    h("ol", { class: "cmds lines" }, d.lines.map(row)),
    h("button", { class: "btn", onclick: () => { d.lines.push(""); lines(); document.querySelector(`[data-line="${d.lines.length - 1}"]`)?.focus(); } }, "Add window"),
    h("p", { class: "error", id: "tpl-error", role: "alert" }),
    h("div", { class: "tpl-actions" },
      h("button", { class: "btn primary", id: "tpl-save", onclick: saveTemplate }, "Save"), " ",
      h("button", { class: "btn", id: "tpl-discard", onclick: () => selectTemplate(T.sel, true) }, "Discard changes"), " ",
      T.sel ? h("button", { class: "btn", onclick: deleteTemplate }, "Delete") : null),
    h("h3", {}, "Preview"),
    h("label", { class: "field key" }, "For ticket",
      h("input", { type: "text", value: T.key, placeholder: sampleKey(), spellcheck: false, id: "tpl-key",
        oninput: e => { T.key = e.target.value; tplPreviewSoon(); } })),
    h("div", { id: "tpl-preview" }));
}

function renderTplPreview() {
  const T = ui.tpl;
  if (!T?.draft || view() !== "templates") return;
  const { template, errors } = parsed(T.draft), dirty = tplDirty();
  $("tpl-save").disabled = !dirty && T.sel !== "";
  $("tpl-discard").hidden = !dirty;
  errors.forEach((e, i) => { const el = document.querySelector(`[data-line-error="${i}"]`); if (el) el.textContent = e; });
  const P = T.preview;
  $("tpl-error").textContent = P?.error ?? "";
  const key = sampleKey(), id = template.id;
  const picks = !P ? "" : P.picks === id ? `${key} opens with this template${dirty || T.sel === "" ? " once saved" : ""}.`
    : P.picks ? `${key} opens with "${T.list.templates.find(t => t.id === P.picks)?.name ?? P.picks}" instead; it matches more specifically or sorts first.`
    : `No template claims ${key}, so it opens jira.launch.`;
  const col = (argv, i) => {
    const w = windowOf(argv);
    return h("li", { class: "tcol " + w.kind }, h("span", { class: "kind" }, `${i + 1} · ${w.kind}`), h("span", { class: "what" }, w.what),
      h("code", { title: argv.join(" ") }, joinArgs(argv)));
  };
  const canOpen = T.list.open && T.sel && !dirty;
  $("tpl-preview").replaceChildren(
    h("p", { class: "picks" }, picks),
    P ? h("ol", { class: "columns" }, P.commands.length ? P.commands.map(col) : h("li", { class: "empty" }, "Nothing would open.")) : h("p", { class: "empty" }, "Loading…"),
    T.list.open ? h("button", { class: "btn", disabled: !canOpen, title: canOpen ? "" : "Save first",
      onclick: openWithTemplate }, `Open ${key} with this template`) : null);
}

// ---- goal and reminders (reminders.toml, shared with niriban-shell) ----

async function loadReminders() {
  const r = await act(() => api("GET", "/api/reminders"));
  if (!r) return;
  ui.rem = { saved: r, draft: toDraft(r), error: "", liveKey: JSON.stringify(ui.live?.reminders ?? null) };
  renderReminders();
}

const remDirty = () => !!ui.rem && JSON.stringify(ui.rem.draft) !== JSON.stringify(toDraft(ui.rem.saved));

async function saveReminders() {
  const { settings, error } = fromDraft(ui.rem.draft);
  if (error) { ui.rem.error = error; return renderReminders(); }
  const ok = await act(async () => { await api("PUT", "/api/reminders", settings); return true; });
  if (!ok) return;
  ui.rem = { ...ui.rem, saved: { ...settings, saved: true }, draft: toDraft(settings), error: "" };
  toast("Saved");
  renderReminders();
}

function renderReminders() {
  if (!ui.rem) return;
  const d = ui.rem.draft;
  const changed = () => { $("rem-save").disabled = !remDirty(); };
  const num = (k, label, unit, hint) => h("label", { class: "field" }, h("span", {}, label),
    h("input", { type: "number", value: d[k], min: 0, step: k === "goal_hours" ? 0.5 : 5, oninput: e => { d[k] = e.target.value; changed(); } }),
    h("span", { class: "unit" }, unit), hint ? h("span", { class: "hint" }, hint) : null);
  const row = (r, i) => h("li", { class: "timed" },
    h("input", { type: "time", value: r.at, "aria-label": "Time", oninput: e => { r.at = e.target.value; changed(); } }),
    h("input", { type: "text", value: r.text, placeholder: "Reminder text", "aria-label": "Text", class: "text", oninput: e => { r.text = e.target.value; changed(); } }),
    h("span", { class: "days", role: "group", "aria-label": daysText(r.days) }, ["S", "M", "T", "W", "T", "F", "S"].map((n, day) =>
      h("button", { class: "day-toggle" + (r.days.includes(day) ? " on" : ""), "aria-pressed": String(r.days.includes(day)),
        title: ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"][day],
        onclick: () => { r.days = r.days.includes(day) ? r.days.filter(x => x !== day) : [...r.days, day]; renderReminders(); } }, n))),
    h("label", { class: "check", title: "Offer to open the board when it fires" },
      h("input", { type: "checkbox", checked: r.action === "today", onchange: e => { r.action = e.target.checked ? "today" : ""; changed(); } }), "Open board"),
    h("button", { class: "btn small", title: "Remove", onclick: () => { d.timed.splice(i, 1); renderReminders(); } }, "Remove"));
  const up = ui.live?.upcoming ?? [];
  $("reminders-view").replaceChildren(
    h("header", { class: "day-head" }, h("h2", {}, "Goal and reminders"),
      h("span", { class: "note" }, ui.rem.saved.saved === false ? "Defaults: nothing saved yet" : "Shared with niriban-shell")),
    h("section", { class: "rem-group" }, h("h3", {}, "Daily goal"),
      num("goal_hours", "Aim for", "hours a day", "The ring in the shell and the bar at the top here")),
    h("section", { class: "rem-group" }, h("h3", {}, "Breaks"),
      num("break_after_min", "Remind me after", "minutes of work", "0 turns it off"),
      num("break_repeat_min", "Then again every", "minutes"),
      num("away_reset_min", "Away this long counts as a break", "minutes")),
    h("section", { class: "rem-group" }, h("h3", {}, "No task"),
      num("no_task_after_min", "Remind me after", "minutes without a task", "Meetings count as a task; 0 turns it off")),
    h("section", { class: "rem-group" }, h("h3", {}, "At set times"),
      h("ol", { class: "timed-list" }, d.timed.map(row)),
      h("button", { class: "btn small", onclick: () => { d.timed.push({ at: "", text: "", days: [1, 2, 3, 4, 5], action: "" }); renderReminders();
        $("reminders-view").querySelector(".timed:last-child input")?.focus(); } }, "Add a reminder"),
      up.length ? h("p", { class: "note" }, "Still to come today: " + up.map(r => `${r.at} ${r.text}`).join(" · ")) : null),
    h("section", { class: "rem-group" }, h("h3", {}, "Notifications"), h("p", { class: "note" }, notifyStatus())),
    ui.rem.error ? h("p", { class: "error", role: "alert" }, ui.rem.error) : null,
    h("div", { class: "actions" },
      h("button", { class: "btn", onclick: () => { ui.rem.draft = toDraft(ui.rem.saved); ui.rem.error = ""; renderReminders(); } }, "Revert"),
      h("button", { id: "rem-save", class: "btn primary", disabled: !remDirty(), onclick: saveReminders }, "Save")));
}

// syncReminders shows a save made elsewhere (the shell, a hand edit) unless this form has unsaved edits.
function syncReminders() {
  const key = JSON.stringify(ui.live?.reminders ?? null);
  if (!ui.rem || key === ui.rem.liveKey) return;
  const first = ui.rem.liveKey === undefined;
  ui.rem.liveKey = key;
  if (first || remDirty() || !ui.live?.reminders) return;
  ui.rem.saved = { ...ui.live.reminders, saved: true };
  ui.rem.draft = toDraft(ui.live.reminders);
  if (view() === "reminders") renderReminders();
}

function notifyStatus() {
  if (ui.live?.shell) return "niriban-shell is running and shows prompts and reminders itself, so this page doesn't notify.";
  if (!("Notification" in window)) return "This browser can't show notifications; prompts and reminders show at the top of this page.";
  return { granted: "On: prompts and reminders notify while this page is open in the background.",
    denied: "Blocked in the browser's site settings; prompts and reminders still show at the top of this page.",
    default: "Off: use “Notify me” at the top to get them while this page is in the background." }[Notification.permission];
}

// ---- routing ----

// Views are #board, #review, #rules, #templates, #reminders, #day[/YYYY-MM-DD] and #week[/YYYY-MM-DD].
// #rules?QUERY (from a check-in) drafts a rule for the window it names.
function route() {
  const [path, query = ""] = location.hash.slice(1).split("?");
  const [name, date] = path.split("/");
  return { view: ["day", "review", "week", "rules", "templates", "reminders"].includes(name) ? name : "board", date: /^\d{4}-\d{2}-\d{2}$/.test(date) ? date : null, query };
}
function view() { return route().view; }

function show() {
  const { view: v, date, query } = route();
  if (v === "rules" && query) return draftFromLink(query);
  for (const name of ["board", "day", "review", "week", "rules", "templates", "reminders"]) $(name + "-view").hidden = v !== name;
  for (const a of document.querySelectorAll("nav a")) {
    if (a.dataset.view === v) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  }
  if (v === "day") loadDay(date ?? ui.day?.day ?? todayStr());
  else if (v === "rules") { if (ui.rules) { renderRules(); previewSoon(); } else loadRules(); }
  else if (v === "reminders") { if (ui.rem && !remDirty()) renderReminders(); else if (!ui.rem) loadReminders(); }
  else if (v === "templates") { if (ui.tpl) { renderTemplates(); tplPreviewSoon(); } else loadTemplates(); }
  else { if (v === "week") loadWeek(date ?? ui.week?.from ?? todayStr()); renderBoard(); loadBoard(); }
}

window.addEventListener("hashchange", show);
window.addEventListener("beforeunload", e => { if (dirty() || tplDirty() || remDirty()) e.preventDefault(); });
window.addEventListener("focus", () => { if (view() !== "day") loadBoard(); });
setInterval(renderNow, 15000);
setInterval(() => { if (view() !== "day") loadBoard(); }, 60000);
connect();
loadBoard();
show();
