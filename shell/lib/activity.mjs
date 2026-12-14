// Per-day activity for the calendar, from `niriban month -json` and the live state stream.

const pad = n => String(n).padStart(2, "0");
const defaultGoal = 6; // hours; the daemon's default, for when the goal is off
const topItems = 3;

export function monthKey(d) { return `${d.getFullYear()}-${pad(d.getMonth() + 1)}`; }
export function dayKey(d) { return `${monthKey(d)}-${pad(d.getDate())}`; }

// level is how strongly to shade a day: 0 nothing, 1 to 3 on the way to the goal, 4 goal met.
export function level(sec, goalHours) {
  if (!(sec >= 60)) return 0;
  const f = sec / ((goalHours || defaultGoal) * 3600);
  return f >= 1 ? 4 : f >= 0.6 ? 3 : f >= 0.3 ? 2 : 1;
}

export function byDay(month) {
  return (month?.days ?? []).reduce((days, d) => Object.assign(days, { [d.day]: d }), {});
}

// live gives the state stream's current day the shape of a loaded one.
export function live(state) {
  if (!state?.today) return null;
  const t = state.today;
  return { day: state.day, tracked_sec: t.tracked_sec, meeting_sec: t.meeting_sec,
    contexts: (t.contexts ?? []).slice(0, topItems),
    tasks: (t.tasks ?? []).filter(x => x.name !== "Unassigned").slice(0, topItems) };
}

// total sums the days of one month and counts those with time.
export function total(days, month) {
  const worked = Object.entries(days).filter(([k, d]) => k.startsWith(month + "-") && d.tracked_sec > 0);
  return { sec: worked.reduce((s, [, d]) => s + d.tracked_sec, 0), days: worked.length };
}
