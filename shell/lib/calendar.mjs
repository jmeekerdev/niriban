// Week layout and clock/date patterns (Qt.formatDate/formatTime syntax) from shell settings.

const days = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];
const datePresets = { short: "ddd d MMM", us: "ddd MMM d", long: "dddd d MMMM", iso: "yyyy-MM-dd", off: "" };

// lead is how many cells of the previous month precede the 1st, for a week starting on weekStart (0 = Sunday).
export function lead(firstOfMonth, weekStart) {
  return (firstOfMonth.getDay() - weekStart + 7) % 7;
}

export function weekdays(weekStart) {
  return days.map((_, i) => days[(i + weekStart) % 7]);
}

// timeFormat uses a custom pattern when set, else builds one from the 24-hour and seconds toggles.
export function timeFormat(s) {
  if (s.timeFormat) return s.timeFormat;
  return (s.clock24 ? "HH:mm" : "h:mm") + (s.showSeconds ? ":ss" : "") + (s.clock24 ? "" : " AP");
}

export function dateFormat(key) {
  if (!key) return datePresets.short;
  return key in datePresets ? datePresets[key] : key;
}
