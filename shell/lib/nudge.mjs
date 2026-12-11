// What a prompt from the daemon's state stream says; its answers come with it (see package nudge).
import { dur } from "./format.mjs";

const ticket = /^[A-Z][A-Z0-9]+-\d+$/;

// choiceIcons gives each answer an icon; task:KEY answers use "task".
export const choiceIcons = {
  people: "user", meeting: "video", break: "coffee", ignore: "x", review: "list", done: "moon", yes: "check",
  fix: "sliders", board: "list", fine: "check", first: "play", drop: "trash", keep: "check", plan: "plus",
  later: "clock", today: "moon", task: "target", rule: "sparkle",
};

const taskLine = t => t ? [t.key, t.title].filter(Boolean).join(" ") : "";

const views = {
  away: (p, hm) => ({ icon: "coffee", title: `You were away ${dur(p.sec)}`, body: `${hm(p.from)}–${hm(p.to)}. What was it?` }),
  eod: p => ({ icon: "moon", title: "End of the day", body: `${p.open} planned item${p.open === 1 ? " is" : "s are"} still open.` }),
  long: (p, hm) => ({ icon: "clock", title: `Still on ${p.task?.key || p.task?.title}?`, body: `${dur(p.sec)} since ${hm(p.from)}.` }),
  untasked: (p, hm) => ({ icon: "target", title: `${dur(p.sec)} on no task`, body: `Since ${hm(p.from)}. Was it one of these?` }),
  drift: p => ({ icon: "target", title: "Midday check", body: `${p.count} planned, ${p.touched ?? 0} touched, ~${dur(p.sec)} left.` }),
  defer: p => ({ icon: "calendar", title: `Put off ${p.count} days`, body: taskLine(p.task) }),
  stalled: p => ({ icon: "warn", title: `Untouched for ${p.count} days`, body: taskLine(p.task) }),
};

// promptView turns a prompt into an icon, title, body, answer buttons and an optional resume line; hm formats an ISO time.
export function promptView(p, hm) {
  const v = (views[p.kind] ?? views.away)(p, hm);
  const choices = (p.choices ?? []).map(c => Object.assign({}, c,
    { icon: choiceIcons[c.open === "review" ? "review" : c.id.startsWith("task:") ? "task" : c.id] ?? "check" }));
  const r = p.resume;
  return Object.assign(v, { choices,
    resume: r ? { text: `Before that: ${r.task || r.label} · ${dur(r.sec)}`, key: ticket.test(r.task ?? "") ? r.task : "" } : null });
}

// asksDetails is true for answers that log an absence, which take a title and a length before sending.
export function asksDetails(p, choice) {
  return p.kind === "away" && (choice.id === "meeting" || choice.id === "people");
}

// answerArgs builds `niriban nudge answer`; min is sent only when shorter than the whole absence (full).
export function answerArgs(id, choice, note = "", min = 0, full = 0) {
  const args = ["nudge", "answer"];
  if (note.trim()) args.push("-note", note.trim());
  if (min > 0 && min < full) args.push("-min", String(min));
  return args.concat([id, choice]);
}
