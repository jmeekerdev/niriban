// Week view logic: per-day bars and the cards that keep getting carried over.

const STUCK = 3; // carried over this many days or more is worth a look

const dateOf = day => { const [y, m, d] = day.split("-").map(Number); return new Date(Date.UTC(y, m - 1, d)); };

const weekend = day => [0, 6].includes(dateOf(day).getUTCDay());

// dayBars splits each day into focus, meeting and people parts, as percent of the busiest day.
// Weekend days with nothing tracked are left out.
export function dayBars(week) {
  const max = Math.max(1, ...week.days.map(d => d.tracked_sec));
  return week.days.filter(d => d.tracked_sec || !weekend(d.day)).map(d => {
    const focus_sec = d.tracked_sec - d.meeting_sec - d.people_sec;
    const parts = [["focus", focus_sec], ["meeting", d.meeting_sec], ["people", d.people_sec]]
      .filter(([, sec]) => sec > 0).map(([kind, sec]) => ({ kind, sec, pct: sec / max * 100 }));
    return { ...d, focus_sec, parts };
  });
}

// stuck lists today's open plan items carried over at least STUCK days, longest first.
export function stuck(board) {
  if (!board) return [];
  const tasks = new Map(board.tasks.map(t => [t.id, t]));
  return board.plan.filter(p => p.deferrals >= STUCK && tasks.get(p.id) && !tasks.get(p.id).done)
    .map(p => ({ ...tasks.get(p.id), deferrals: p.deferrals }))
    .sort((a, b) => b.deferrals - a.deferrals);
}

// weekday names a YYYY-MM-DD day, e.g. "Mon 4 Jan".
export function weekday(day) {
  const d = dateOf(day);
  return `${d.toLocaleDateString("en-GB", { weekday: "short", timeZone: "UTC" })} ${d.getUTCDate()} ${d.toLocaleDateString("en-GB", { month: "short", timeZone: "UTC" })}`;
}

// shiftWeek moves a day by n weeks.
export function shiftWeek(day, n) {
  const d = dateOf(day);
  d.setUTCDate(d.getUTCDate() + 7 * n);
  return d.toISOString().slice(0, 10);
}
