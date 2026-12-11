// The daemon decides when reminders fire (package remind); these help the shell show and edit them.

export function defaults() {
  return { goal_hours: 6, break_after_min: 90, break_repeat_min: 20, away_reset_min: 5, no_task_after_min: 45, timed: [] };
}

// fromLegacy reads the reminder settings shell.json held before the daemon owned them.
export function fromLegacy(s) {
  const d = defaults();
  const pick = (k, def) => (typeof s[k] === "number" ? s[k] : def);
  return {
    goal_hours: pick("dailyGoalHours", d.goal_hours), break_after_min: pick("breakAfterMin", d.break_after_min),
    break_repeat_min: pick("breakRepeatMin", d.break_repeat_min), away_reset_min: pick("awayResetMin", d.away_reset_min),
    no_task_after_min: pick("unassignedAfterMin", d.no_task_after_min),
    timed: (s.timedReminders ?? []).map(timed),
  };
}

function timed(r) {
  const out = { at: r.at, text: r.text };
  if (r.days) out.days = r.days;
  if (r.action) out.action = r.action;
  return out;
}

// fresh lists the alerts whose ids aren't in seen.
export function fresh(alerts, seen) {
  return (alerts ?? []).filter(a => !seen.includes(a.id));
}

// remember adds ids to seen, keeping the latest 100.
export function remember(seen, ids) {
  return [...seen, ...ids].slice(-100);
}

export function same(a, b) {
  return JSON.stringify(a) === JSON.stringify(b);
}
