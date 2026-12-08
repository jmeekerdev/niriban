// Stable per-label colours for charts: the same context always gets the same slot.

export function slot(label, n) {
  let h = 2166136261;
  for (let i = 0; i < label.length; i++) h = Math.imul(h ^ label.charCodeAt(i), 16777619);
  return Math.abs(h) % n;
}

// greeting picks a salutation for the hour.
export function greeting(hour) {
  return hour < 5 ? "Working late" : hour < 12 ? "Good morning" : hour < 18 ? "Good afternoon" : "Good evening";
}
