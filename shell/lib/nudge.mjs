// What a prompt from the daemon's state stream says and offers (see package nudge).
import { dur } from "./format.mjs";

const ticket = /^[A-Z][A-Z0-9]+-\d+$/;

// promptView turns a prompt into a title, body, answer buttons and an optional resume line; hm formats an ISO time.
export function promptView(p, hm) {
  if (p.kind === "eod") {
    return { icon: "moon", title: "End of the day", resume: null,
      body: `${p.open} planned item${p.open === 1 ? " is" : "s are"} still open.`,
      choices: [{ id: "review", label: "Review" }, { id: "done", label: "Not today" }] };
  }
  const r = p.resume;
  return { icon: "coffee", title: `You were away ${dur(p.sec)}`, body: `${hm(p.from)}–${hm(p.to)}. What was it?`,
    choices: [{ id: "people", label: "Drop-in / 1:1" }, { id: "meeting", label: "Meeting" },
      { id: "break", label: "Break" }, { id: "ignore", label: "Ignore" }],
    resume: r ? { text: `Before that: ${r.task || r.label} · ${dur(r.sec)}`, key: ticket.test(r.task ?? "") ? r.task : "" } : null };
}
