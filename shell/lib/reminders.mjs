// Reminder rules evaluated against niriban's live state and the clock; returns what to show and updated memory.
import { merge } from "./obj.mjs";

export function defaults() {
  return {
    breakAfterMin: 90,     // continuous credited time before a break nudge; 0 disables
    breakRepeatMin: 20,
    awayResetMin: 5,       // away this long counts as a break
    unassignedAfterMin: 45, // working this long with no task; 0 disables
    timed: [],             // [{at: "HH:MM", text, days: [0-6, Sunday = 0], action}]
  };
}

const MIN = 60000;
const pad = n => String(n).padStart(2, "0");
const dayKey = d => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
const lateWindowMin = 30;

export function evaluate(now, state, cfg, mem) {
  const t = now.getTime();
  const m = merge(mem, { timedFired: merge(mem.timedFired ?? {}) });
  const fire = [];
  if (state) {
    fire.push(...activity(t, state.current, cfg, m));
  }
  fire.push(...timed(now, cfg, m));
  return { mem: m, fire };
}

function activity(t, cur, cfg, m) {
  const fire = [];
  if (!cur) {
    if (m.awaySince == null) m.awaySince = t;
    return fire;
  }
  // Away longer than awayResetMin (seen directly, or as a gap such as a suspend) counts as a break.
  const reset = cfg.awayResetMin * MIN;
  if (m.activeSince == null || (m.awaySince != null && t - m.awaySince > reset) || (m.awaySince == null && t - (m.lastActive ?? 0) > reset + 2 * MIN)) {
    m.activeSince = t;
    m.breakAt = null;
  }
  m.awaySince = null;
  m.lastActive = t;
  const worked = (t - m.activeSince) / MIN;
  if (cfg.breakAfterMin > 0 && worked >= cfg.breakAfterMin && (m.breakAt == null || t - m.breakAt >= cfg.breakRepeatMin * MIN)) {
    m.breakAt = t;
    fire.push({ kind: "break", title: "Time for a break", body: `You've been at it for ${Math.round(worked)} minutes.` });
  }
  if (cur.task || cur.meeting) {
    m.unassignedSince = null;
  } else {
    if (m.unassignedSince == null) m.unassignedSince = t;
    if (cfg.unassignedAfterMin > 0 && t - m.unassignedSince >= cfg.unassignedAfterMin * MIN) {
      m.unassignedSince = t;
      fire.push({ kind: "unassigned", title: "No task", body: `${cur.label} has had no task for ${cfg.unassignedAfterMin} minutes.`, action: "today" });
    }
  }
  return fire;
}

// Today's timed reminders not yet past (a reminder at this very minute still counts), soonest first.
export function upcoming(now, timed) {
  const nowMin = now.getHours() * 60 + now.getMinutes();
  return (timed ?? [])
    .filter(r => !r.days || r.days.includes(now.getDay()))
    .filter(r => minuteOf(r.at) >= nowMin)
    .sort((a, b) => minuteOf(a.at) - minuteOf(b.at));
}

function minuteOf(at) {
  const [h, m] = String(at).split(":").map(Number);
  return h * 60 + m;
}

function timed(now, cfg, m) {
  const today = dayKey(now);
  for (const k of Object.keys(m.timedFired)) if (!k.startsWith(today)) delete m.timedFired[k];
  const fire = [];
  const nowMin = now.getHours() * 60 + now.getMinutes();
  for (const r of cfg.timed ?? []) {
    const due = minuteOf(r.at);
    const key = `${today} ${r.at} ${r.text}`;
    if (r.days && !r.days.includes(now.getDay())) continue;
    if (nowMin < due || nowMin - due > lateWindowMin || m.timedFired[key]) continue;
    m.timedFired[key] = true;
    fire.push({ kind: "timed", title: "Reminder", body: r.text, action: r.action ?? "" });
  }
  return fire;
}
