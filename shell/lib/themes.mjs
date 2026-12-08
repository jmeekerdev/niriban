// Colour themes. Each must pass the contrast checks in tests/themes.test.mjs.

export const keys = ["bg", "base", "mantle", "surface", "surfaceHi", "border", "text", "subtext", "muted",
  "accent", "accent2", "grad", "onAccent", "good", "warn", "bad", "info"];

export const themes = {
  Nebula: { dark: true, bg: "#0b0b16", base: "#141425", mantle: "#0f0f1d", surface: "#1d1d33", surfaceHi: "#28284a", border: "#363660",
    text: "#ecebff", subtext: "#b8b4dc", muted: "#7f7baa", accent: "#a78bfa", accent2: "#22d3ee", grad: "#22d3ee", onAccent: "#120a2a",
    good: "#4ade80", warn: "#fbbf24", bad: "#f87171", info: "#60a5fa" },
  Ember: { dark: true, bg: "#120c0a", base: "#1a1210", mantle: "#150e0c", surface: "#261a16", surfaceHi: "#352520", border: "#4d342a",
    text: "#fcefe8", subtext: "#dcc2b5", muted: "#a08374", accent: "#fb923c", accent2: "#f43f5e", grad: "#f43f5e", onAccent: "#1f0d03",
    good: "#a3e635", warn: "#facc15", bad: "#f05252", info: "#38bdf8" },
  Glacier: { dark: true, bg: "#0c1219", base: "#121b25", mantle: "#0e161f", surface: "#1a2634", surfaceHi: "#243446", border: "#33495f",
    text: "#e9f2fb", subtext: "#b6c7d9", muted: "#7d93ab", accent: "#7dd3fc", accent2: "#818cf8", grad: "#818cf8", onAccent: "#04202e",
    good: "#6ee7b7", warn: "#fcd34d", bad: "#fb7185", info: "#93c5fd" },
  Verdant: { dark: true, bg: "#0a120e", base: "#101a15", mantle: "#0c1511", surface: "#17251e", surfaceHi: "#21342a", border: "#2f4a3a",
    text: "#e9f6ee", subtext: "#b8d4c2", muted: "#7f9f8a", accent: "#34d399", accent2: "#a3e635", grad: "#a3e635", onAccent: "#03201a",
    good: "#4ade80", warn: "#fde047", bad: "#f87171", info: "#5eead4" },
  Sakura: { dark: true, bg: "#140c12", base: "#1c121a", mantle: "#170e15", surface: "#281a25", surfaceHi: "#382434", border: "#51344a",
    text: "#fdecf5", subtext: "#e2bfd2", muted: "#a8849e", accent: "#f472b6", accent2: "#c084fc", grad: "#c084fc", onAccent: "#2a0518",
    good: "#86efac", warn: "#fcd34d", bad: "#fb7185", info: "#a5b4fc" },
  Graphite: { dark: true, bg: "#0a0a0a", base: "#121212", mantle: "#0e0e0e", surface: "#1b1b1b", surfaceHi: "#262626", border: "#383838",
    text: "#f5f5f5", subtext: "#c4c4c4", muted: "#8c8c8c", accent: "#e5e5e5", accent2: "#a3a3a3", grad: "#a3a3a3", onAccent: "#111111",
    good: "#86efac", warn: "#fde68a", bad: "#fca5a5", info: "#bfdbfe" },
  Paper: { dark: false, bg: "#e9e2d8", base: "#faf6f0", mantle: "#f3ede5", surface: "#f1ebe3", surfaceHi: "#e7dfd4", border: "#d6cbbd",
    text: "#2a2420", subtext: "#574d45", muted: "#857a70", accent: "#c2410c", accent2: "#0f766e", grad: "#e8590c", onAccent: "#ffffff",
    good: "#15803d", warn: "#a16207", bad: "#b91c1c", info: "#1d4ed8" },
  Daylight: { dark: false, bg: "#e3eaf3", base: "#f8fafc", mantle: "#f1f5f9", surface: "#eef2f7", surfaceHi: "#e2e8f0", border: "#cbd5e1",
    text: "#0f172a", subtext: "#334155", muted: "#64748b", accent: "#4f46e5", accent2: "#0e7490", grad: "#7c3aed", onAccent: "#ffffff",
    good: "#15803d", warn: "#b45309", bad: "#dc2626", info: "#2563eb" },
};

function luminance(hex) {
  const c = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map(v => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];
}

export function contrast(a, b) {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p);
  return (x + 0.05) / (y + 0.05);
}
