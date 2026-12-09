// Day view logic: fold a day's segments into rows worth reading and editing.

const joinGap = 60 * 1000; // neighbours this close with the same context are one run
const showGap = 60 * 1000; // untracked time at least this long gets its own row

const ms = iso => Date.parse(iso);
const sameContext = (a, b) => a.label === b.label && (a.task ?? "") === (b.task ?? "") &&
  !!a.meeting === !!b.meeting && (a.user ?? "") === (b.user ?? "") && !!a.manual === !!b.manual;

// runs merges neighbouring segments, folds runs of brief ones (< briefSec) and marks gaps.
export function runs(segments, briefSec) {
  const merged = [];
  for (const s of segments) {
    const last = merged.at(-1);
    if (last && sameContext(last, s) && ms(s.start) - ms(last.end) < joinGap) {
      last.end = s.end;
      last.sec += s.sec;
    } else merged.push({ kind: "run", ...s });
  }
  const rows = [];
  let brief = [];
  const flush = () => {
    if (brief.length === 1) rows.push(brief[0]);
    else if (brief.length > 1) rows.push({ kind: "brief", start: brief[0].start, end: brief.at(-1).end, count: brief.length,
      sec: brief.reduce((n, r) => n + r.sec, 0), labels: [...new Set(brief.map(r => r.label))] });
    brief = [];
  };
  for (const r of merged) {
    if (r.sec < briefSec) { brief.push(r); continue; }
    flush();
    rows.push(r);
  }
  flush();
  const out = [];
  for (const r of rows) {
    const prev = out.at(-1);
    if (prev && ms(r.start) - ms(prev.end) >= showGap) out.push({ kind: "gap", start: prev.end, end: r.start, sec: (ms(r.start) - ms(prev.end)) / 1000 });
    out.push(r);
  }
  return out;
}

const pad = n => String(n).padStart(2, "0");

// hhmm shows an ISO time as local HH:MM.
export function hhmm(iso) {
  const d = new Date(iso);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

// localISO turns a day and a local HH:MM into an ISO instant.
export function localISO(day, time) {
  const [y, m, d] = day.split("-").map(Number);
  const [h, mi] = time.split(":").map(Number);
  return new Date(y, m - 1, d, h, mi).toISOString();
}
