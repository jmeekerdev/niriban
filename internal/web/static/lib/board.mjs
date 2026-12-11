// Board logic: which column each card is in, and what a drag asks of the server.

const pad = n => String(n).padStart(2, "0");

// dur formats seconds as "42m" or "1h 05m", like the shell and `niriban today`.
export function dur(sec) {
  if (sec <= 0) return "0m";
  if (sec < 60) return "<1m";
  const m = Math.floor(sec / 60);
  return m < 60 ? `${m}m` : `${Math.floor(m / 60)}h ${pad(m % 60)}m`;
}

// timeOf finds today's time for a task: tickets by key, ad-hoc items by their label.
function timeOf(state) {
  const tasks = new Map((state?.today?.tasks ?? []).map(t => [t.name, t.sec]));
  const labels = new Map((state?.today?.contexts ?? []).map(t => [t.name, t.sec]));
  return t => (t.key ? tasks.get(t.key) : labels.get(t.title)) ?? 0;
}

function isCurrent(t, state) {
  const c = state?.current;
  return !!c && (t.key ? c.task === t.key : !c.task && c.label === t.title);
}

// columns splits the board into backlog, today, progress and done; cards carry today's time.
export function columns(board, state) {
  const secOf = timeOf(state);
  const status = new Map((board.issues ?? []).map(i => [i.key, i.status]));
  const plan = new Map(board.plan.map(p => [p.id, p]));
  const card = (t, p) => ({ id: t.id, key: t.key ?? "", title: t.title, url: t.url ?? "", source: t.source ?? "", done: !!t.done,
    started: !!p?.started, deferrals: p?.deferrals ?? 0, sec: secOf(t), current: isCurrent(t, state), status: status.get(t.key) ?? "" });
  const out = { backlog: [], today: [], progress: [], done: [] };
  const byId = new Map(board.tasks.map(t => [t.id, t]));
  for (const p of board.plan) {
    const t = byId.get(p.id);
    if (!t) continue;
    const c = card(t, p);
    if (c.done) out.done.push(c);
    else if (c.started || c.sec > 0 || c.current) out.progress.push(c);
    else out.today.push(c);
  }
  const byKey = new Map(board.tasks.filter(t => t.key).map(t => [t.key, t]));
  for (const i of board.issues ?? []) {
    const t = byKey.get(i.key);
    if (t && (plan.has(t.id) || t.done)) continue;
    out.backlog.push({ ...card({ key: i.key, title: i.summary, url: i.url, source: i.source }, null), id: t?.id ?? null });
  }
  const issueKeys = new Set((board.issues ?? []).map(i => i.key));
  for (const t of board.tasks) {
    if (plan.has(t.id) || issueKeys.has(t.key)) continue;
    (t.done ? out.done : out.backlog).push(card(t, null));
  }
  return out;
}

// opensWorkspace: tickets open their workspace when started; local items (#key) and ad-hoc ones run a timer.
export function opensWorkspace(key) {
  return !!key && !key.startsWith("#");
}

// finishTitle explains the Done button: whether it also marks the task done at its source.
export function finishTitle(card, sources) {
  const s = (sources ?? []).find(s => s.name === card.source);
  return card.key && s?.finish ? `Finish it and mark it done in ${s.name}` : "Finish it";
}

// planPos turns a slot in a column (counted with the dragged card still in it) into a plan index; -1 appends.
export function planPos(plan, cards, slot, dragged = null) {
  const ids = plan.map(p => p.id).filter(id => id !== dragged);
  const next = cards.slice(slot).find(c => c.id !== dragged);
  if (next) return ids.indexOf(next.id);
  const prev = cards.slice(0, slot).reverse().find(c => c.id !== dragged);
  return prev ? ids.indexOf(prev.id) + 1 : -1;
}

// moves lists the requests a drop makes, in order, or null if the drop isn't allowed.
// "done-by-key" marks a ticket done once planning it has given it an id.
export function moves(card, from, to, pos = -1) {
  const plan = card.id == null ? { key: card.key, title: card.title, pos } : { id: card.id, pos };
  const reopen = from === "done" ? [["POST", `/api/tasks/${card.id}/reopen`]] : [];
  if (from === "progress" && (to === "today" || to === "backlog")) return null;
  switch (to) {
    case "backlog":
      return from === "backlog" ? [] : [...reopen, ["DELETE", `/api/plan/${card.id}`]];
    case "today":
      return [...reopen, ["POST", "/api/plan", plan]];
    case "progress":
      return card.id == null ? [["POST", "/api/plan", plan], ["start-by-key", card.key]] : [["POST", `/api/tasks/${card.id}/start`]];
    case "done":
      return card.id == null ? [["POST", "/api/plan", { ...plan, pos: -1 }], ["done-by-key", card.key]] : [["POST", `/api/tasks/${card.id}/done`]];
  }
  return null;
}

// review lists the day's unfinished planned work for the end-of-day review, most time first.
export function review(cols) {
  return [...cols.progress, ...cols.today].sort((a, b) => b.sec - a.sec);
}
