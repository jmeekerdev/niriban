// Lock screen helpers: clock patterns, the item paused by the lock, and goal progress.

// clockPattern is the lock clock's Qt pattern; split marks a 12-hour clock whose AM/PM is drawn smaller.
export function clockPattern(s) {
  if (s.timeFormat) return { pattern: s.timeFormat, split: false };
  const time = (s.clock24 ? "HH:mm" : "h:mm") + (s.lockSeconds ? ":ss" : "");
  return s.clock24 ? { pattern: time, split: false } : { pattern: time + " AP", split: true };
}

// splitClock separates a formatted 12-hour time from its AM/PM.
export function splitClock(text, split) {
  const i = text.lastIndexOf(" ");
  return split && i > 0 ? { time: text.slice(0, i), suffix: text.slice(i + 1) } : { time: text, suffix: "" };
}

// hhmm formats a reminder's "HH:MM" in 24- or 12-hour style.
export function hhmm(at, clock24) {
  const [h, m] = String(at).split(":").map(Number);
  const mm = String(m).padStart(2, "0");
  if (clock24) return `${String(h).padStart(2, "0")}:${mm}`;
  return `${h % 12 || 12}:${mm} ${h < 12 ? "AM" : "PM"}`;
}

// snapshot is what was credited at lock time (now, ms): the current item, else the last one if it ended within maxAgeSec.
export function snapshot(current, currentSec, last, now, maxAgeSec) {
  const pick = (c, sec, at) => ({ label: c.label, task: c.task ?? "", meeting: !!c.meeting, sec: Math.floor(sec), at });
  if (current) return pick(current, currentSec, now);
  if (last && now - last.at <= maxAgeSec * 1000) return pick(last, last.sec, last.at);
  return null;
}

// goal is progress toward the daily goal (value may pass 1) and the seconds still to go.
export function goal(trackedSec, goalHours) {
  const target = goalHours * 3600;
  if (target <= 0) return { value: 0, left: 0 };
  return { value: trackedSec / target, left: Math.max(0, target - trackedSec) };
}

// lockDate is the long date under the clock, month first when the bar uses US order.
export function lockDate(key) {
  return key === "us" ? "dddd, MMMM d" : "dddd, d MMMM";
}

// lockedHint is the command that sets logind's LockedHint, which the niriban daemon records as a lock.
export function lockedHint(sessionPath, locked) {
  return ["gdbus", "call", "--system", "--dest", "org.freedesktop.login1", "--object-path", sessionPath || "/org/freedesktop/login1/session/auto",
    "--method", "org.freedesktop.login1.Session.SetLockedHint", String(locked)];
}
