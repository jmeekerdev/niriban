// The daily goal, reminder settings and browser notifications in the web UI (the rules live in package remind).
import { dur } from "./board.mjs";
import { promptText } from "./prompts.mjs";

// goal is the share of the daily goal done (0–1) and what is left, in words.
export function goal(trackedSec, goalHours) {
  const want = goalHours * 3600;
  if (!(want > 0)) return { frac: 0, text: "" };
  const left = want - trackedSec;
  return { frac: Math.min(1, trackedSec / want), text: left > 0 ? `${dur(left)} to goal` : "goal met" };
}

const dayNames = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const all = [0, 1, 2, 3, 4, 5, 6];

export function daysText(days) {
  const d = [...new Set(days ?? [])].sort();
  if (!d.length || d.length === 7) return "Every day";
  if (d.join() === "1,2,3,4,5") return "Weekdays";
  if (d.join() === "0,6") return "Weekends";
  return d.map(n => dayNames[n]).join(", ");
}

// toDraft turns settings into form values: numbers as text, each reminder's days listed in full.
export function toDraft(s) {
  const text = n => String(n ?? "");
  return { goal_hours: text(s.goal_hours), break_after_min: text(s.break_after_min), break_repeat_min: text(s.break_repeat_min),
    away_reset_min: text(s.away_reset_min), no_task_after_min: text(s.no_task_after_min),
    timed: (s.timed ?? []).map(r => ({ at: r.at, text: r.text, days: r.days?.length ? [...r.days] : [...all], action: r.action ?? "" })) };
}

const fields = [["goal_hours", "daily goal", 0.5], ["break_after_min", "break after", 0], ["break_repeat_min", "repeat break", 1],
  ["away_reset_min", "away counts as a break after", 0], ["no_task_after_min", "no task after", 0]];

// fromDraft checks a form and returns { settings } to save, or { error } naming what is wrong. Blank reminders are dropped.
export function fromDraft(d) {
  const settings = {};
  for (const [k, name, min] of fields) {
    const n = Number(d[k]);
    if (d[k] === "" || !Number.isFinite(n) || n < min || (k === "goal_hours" ? n > 24 : !Number.isInteger(n)))
      return { error: `The ${name} needs a ${k === "goal_hours" ? "number of hours up to 24" : "whole number of minutes"}.` };
    settings[k] = n;
  }
  settings.timed = [];
  for (const r of d.timed) {
    const at = r.at.trim(), text = r.text.trim();
    if (!at && !text) continue;
    if (!/^([01]?\d|2[0-3]):[0-5]\d$/.test(at)) return { error: `"${at}" isn't a time of day (HH:MM).` };
    if (!text) return { error: `The reminder at ${at} needs text.` };
    const out = { at: at.padStart(5, "0"), text };
    const days = [...new Set(r.days)].sort();
    if (days.length && days.length < 7) out.days = days;
    if (r.action) out.action = r.action;
    settings.timed.push(out);
  }
  return { settings };
}

// unseen keeps items whose id isn't in seen.
export function unseen(items, seen) {
  return (items ?? []).filter(x => !seen.has(x.id));
}

// notifyWhen: the shell shows prompts and reminders itself; otherwise notify if allowed and the page isn't in front.
export function notifyWhen({ shell, permission, focused }) {
  return !shell && permission === "granted" && !focused;
}

// notice is a notification's title and body for a reminder alert or a prompt.
export function notice({ kind, item }, hm) {
  if (kind === "alert") return { title: item.title, body: item.body };
  return { title: "niriban", body: promptText(item, hm) };
}

// lastOn is what was credited before the user went away, kept until they are back.
export function lastOn(last, next, now, prev) {
  if (next?.current) return null;
  if (prev?.current) return { label: prev.current.label, at: now };
  return last;
}
