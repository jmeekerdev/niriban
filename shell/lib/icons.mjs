// Line icons on a 24x24 grid, drawn as stroked SVG paths. `dim` is drawn faintly (e.g. weak Wi-Fi bars).

const arcs = ["M2.5 9a14 14 0 0 1 19 0", "M5.5 12.5a9.5 9.5 0 0 1 13 0", "M8.8 15.8a4.6 4.6 0 0 1 6.4 0"];
const dot = "M12 19.5h.01";
const wifi = n => ({ d: [...arcs.slice(3 - n), dot].join(" "), dim: arcs.slice(0, 3 - n).join(" ") });
const speaker = "M4 9h4l5-4v14l-5-4H4z";
const mic = "M12 3a3 3 0 0 1 3 3v5a3 3 0 0 1-6 0V6a3 3 0 0 1 3-3z M5.5 11a6.5 6.5 0 0 0 13 0 M12 17.5V21";
const bell = "M6 16v-5a6 6 0 0 1 12 0v5l1.5 2h-15z M10 20.5a2 2 0 0 0 4 0";
const circle = (cx, cy, r) => `M${cx} ${cy - r}a${r} ${r} 0 1 1 0 ${2 * r}a${r} ${r} 0 1 1 0 ${-2 * r}z`;

export const icons = {
  "wifi-0": wifi(0), "wifi-1": wifi(1), "wifi-2": wifi(2), "wifi-3": wifi(3),
  "wifi-off": { d: "M3 3l18 18 " + dot, dim: arcs.join(" ") },
  ethernet: { d: "M10 3h4v4h-4z M3 17h4v4H3z M17 17h4v4h-4z M12 7v5 M5 17v-3h14v3" },
  "net-off": { d: "M10 3h4v4h-4z M3 17h4v4H3z M17 17h4v4h-4z M3 3l18 18", dim: "M12 7v5 M5 17v-3h14v3" },
  "vol-mute": { d: speaker + " M16.5 9.5l5 5 M21.5 9.5l-5 5" },
  "vol-low": { d: speaker + " M16 9.5a3.5 3.5 0 0 1 0 5" },
  "vol-high": { d: speaker + " M16 9.5a3.5 3.5 0 0 1 0 5 M18.5 6.5a8 8 0 0 1 0 11" },
  mic: { d: mic }, "mic-off": { d: mic + " M4 4l16 16" },
  power: { d: "M12 3v8 M6.3 6.3a8 8 0 1 0 11.4 0" },
  lock: { d: "M7 11h10a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-6a2 2 0 0 1 2-2z M8.5 11V8a3.5 3.5 0 0 1 7 0v3" },
  moon: { d: "M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z" },
  logout: { d: "M10 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h4 M15 8l4 4-4 4 M19 12H9" },
  reboot: { d: "M20 12a8 8 0 1 1-2.34-5.66 M18 3v4h-4" },
  refresh: { d: "M4 12a8 8 0 0 1 13.66-5.66L20 9 M20 4v5h-5 M20 12a8 8 0 0 1-13.66 5.66L4 15 M4 20v-5h5" },
  bell: { d: bell }, "bell-off": { d: bell + " M3 3l18 18" },
  sun: { d: circle(12, 12, 4) + " M12 2.5v2 M12 19.5v2 M5.3 5.3l1.4 1.4 M17.3 17.3l1.4 1.4 M2.5 12h2 M19.5 12h2 M5.3 18.7l1.4-1.4 M17.3 6.7l1.4-1.4" },
  search: { d: circle(11, 11, 7) + " M16 16l4.5 4.5" },
  sliders: { d: "M4 7h9 M17 7h3 M15 5v4 M4 17h3 M11 17h9 M9 15v4" },
  calendar: { d: "M5 5h14a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z M4 10h16 M8 3v4 M16 3v4" },
  clock: { d: circle(12, 12, 9) + " M12 7v5l3 2" },
  check: { d: "M5 12.5l4.5 4.5L19 7.5" },
  x: { d: "M6 6l12 12 M18 6L6 18" },
  "chev-r": { d: "M9 5l7 7-7 7" }, "chev-l": { d: "M15 5l-7 7 7 7" },
  "chev-d": { d: "M5 9l7 7 7-7" }, "chev-u": { d: "M5 15l7-7 7 7" },
  coffee: { d: "M5 9h11v5a5 5 0 0 1-5 5h-1a5 5 0 0 1-5-5z M16 10h1.5a2.5 2.5 0 0 1 0 5H16 M8 3.5v3 M11 3.5v3 M14 3.5v3" },
  sidebar: { d: "M5 4h14a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z M15 4v16" },
  apps: { d: "M4 4h6v6H4z M14 4h6v6h-6z M4 14h6v6H4z M14 14h6v6h-6z" },
  target: { d: circle(12, 12, 9) + " " + circle(12, 12, 5) + " M12 12h.01" },
  list: { d: "M9 6h11 M9 12h11 M9 18h11 M4.5 6h.01 M4.5 12h.01 M4.5 18h.01" },
  video: { d: "M4 7h10a1 1 0 0 1 1 1v8a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V8a1 1 0 0 1 1-1z M15 10.5l5-3v9l-5-3" },
  user: { d: circle(12, 8, 4) + " M4.5 20a7.5 7.5 0 0 1 15 0" },
  bot: { d: "M6 8h12a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z M12 4v4 M9 13h.01 M15 13h.01 M9.5 16h5" },
  play: { d: "M8 5l11 7-11 7z" }, stop: { d: "M7 7h10v10H7z" }, pause: { d: "M8 5v14 M16 5v14" },
  next: { d: "M6 5l10 7-10 7z M18 5v14" }, prev: { d: "M18 5L8 12l10 7z M6 5v14" },
  plus: { d: "M12 5v14 M5 12h14" },
  palette: { d: "M12 3a9 9 0 1 0 0 18c1.2 0 1.8-.9 1.4-2l-.3-.8c-.4-1.1.4-2.2 1.6-2.2H17a4 4 0 0 0 4-4c0-5-4-9-9-9z M7.5 11h.01 M10 7h.01 M15 7.5h.01" },
  monitor: { d: "M4 5h16a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z M8 20h8 M12 16v4" },
  bolt: { d: "M13 3L5 13h6l-1 8 8-10h-6z" },
  bluetooth: { d: "M7 7l10 10-5 4V3l5 4L7 17" },
  info: { d: circle(12, 12, 9) + " M12 11v5 M12 8h.01" },
  warn: { d: "M12 4l9 16H3z M12 10v4 M12 17h.01" },
  trash: { d: "M4 7h16 M9 7V4h6v3 M6 7l1 13h10l1-13" },
  terminal: { d: "M5 4h14a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z M7.5 9.5l3 2.5-3 2.5 M12.5 15h4" },
  globe: { d: circle(12, 12, 9) + " M3 12h18 M12 3c3 3.5 3 14.5 0 18 M12 3c-3 3.5-3 14.5 0 18" },
  chat: { d: "M4 5h16v11H9l-5 4z" },
  sparkle: { d: "M12 3l2 6 6 2-6 2-2 6-2-6-6-2 6-2z" },
  layers: { d: "M12 3l9 5-9 5-9-5z M3 13l9 5 9-5" },
};

export function icon(name) {
  return icons[name] ?? icons.info;
}
