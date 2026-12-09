// Builds `niriban track` arguments from the drawer's track and edit forms.

const pad = n => String(n).padStart(2, "0");

export function hhmm(d) {
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

// parseHHMM reads "9:05", "13:40" or "1:40 pm"; null when it isn't a time.
export function parseHHMM(text) {
  const m = /^(\d{1,2}):(\d{2})\s*(am|pm)?$/i.exec(text.trim());
  if (!m) return null;
  let h = Number(m[1]);
  const min = Number(m[2]), ampm = m[3]?.toLowerCase();
  if (ampm) {
    if (h < 1 || h > 12) return null;
    h = (h % 12) + (ampm === "pm" ? 12 : 0);
  }
  return h < 24 && min < 60 ? { h, m: min } : null;
}

// resolveTime returns the original timestamp when the field still shows it, else "YYYY-MM-DD HH:MM" on day.
export function resolveTime(text, original, day) {
  if (original && text.trim() === hhmm(new Date(original))) return original;
  const t = parseHHMM(text);
  if (!t) return null;
  return `${day.getFullYear()}-${pad(day.getMonth() + 1)}-${pad(day.getDate())} ${pad(t.h)}:${pad(t.m)}`;
}

function flags({ task, meeting }) {
  return [...(task ? ["-task", task] : []), ...(meeting ? ["-meeting"] : [])];
}

export function startArgs(f) {
  return ["start", ...flags(f), "--", ...(f.label ? [f.label] : [])];
}

export function addArgs(f) {
  return ["add", "-from", f.from, "-to", f.to, ...flags(f), ...(f.ignore ? ["-ignore"] : []), "--", ...(f.label ? [f.label] : [])];
}
