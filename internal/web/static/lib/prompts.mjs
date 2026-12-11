// What each prompt from the state stream says in the web UI's prompt bar (see package nudge).
import { dur } from "./board.mjs";

const taskLine = t => [t?.key, t?.title].filter(Boolean).join(" ");

const texts = {
  away: (p, hm) => `You were away ${dur(p.sec)} (${hm(p.from)}–${hm(p.to)}).` +
    (p.resume ? ` Before that: ${p.resume.task || p.resume.label} (${dur(p.resume.sec)}).` : ""),
  eod: p => `End of the day: ${p.open} planned item${p.open === 1 ? "" : "s"} still open.`,
  long: (p, hm) => `Still on ${p.task?.key || p.task?.title}? ${dur(p.sec)} since ${hm(p.from)}.`,
  untasked: (p, hm) => `${dur(p.sec)} on no task since ${hm(p.from)}. Was it one of these?`,
  drift: p => `Midday check: ${p.count} planned, ${p.touched ?? 0} touched, ~${dur(p.sec)} left.`,
  defer: p => `Put off ${p.count} days: ${taskLine(p.task)}.`,
  stalled: p => `Untouched for ${p.count} days: ${taskLine(p.task)}.`,
};

// promptText is a prompt's question as one line; hm formats an ISO time.
export function promptText(p, hm) {
  return (texts[p.kind] ?? (() => "niriban has a question."))(p, hm);
}

// asksDetails is true for answers that log an absence, which take a title and a length before sending.
export function asksDetails(p, c) {
  return p.kind === "away" && (c.id === "meeting" || c.id === "people");
}

// detailsBody is the answer's request body; min is sent only when shorter than the whole absence (full).
export function detailsBody(id, choice, note, min, full) {
  const m = Math.round(Number(min));
  return { id, choice, note: note.trim(), min: m > 0 && m < full ? m : 0 };
}
