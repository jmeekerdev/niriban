// Display formatting shared by the bar, drawer and popups.

const pad = n => String(n).padStart(2, "0");

// dur formats seconds as "42m" or "1h 05m", matching `niriban today`.
export function dur(sec) {
  if (sec <= 0) return "0m";
  if (sec < 60) return "<1m";
  const m = Math.floor(sec / 60);
  return m < 60 ? `${m}m` : `${Math.floor(m / 60)}h ${pad(m % 60)}m`;
}

// clock formats seconds as a running timer: "1:05" or "1:01:05".
export function clock(sec) {
  const s = Math.max(0, Math.floor(sec));
  const h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60;
  return h ? `${h}:${pad(m)}:${pad(s % 60)}` : `${m}:${pad(s % 60)}`;
}

export function pct(fraction) {
  return fraction == null || Number.isNaN(fraction) ? "–" : `${Math.round(fraction * 100)}%`;
}
