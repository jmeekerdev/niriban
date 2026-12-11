// Template editor logic: a template's launch commands are argv lists, edited one shell-like line each.

// splitArgs splits a line into argv like sh does for quotes and backslashes; nothing is expanded.
export function splitArgs(line) {
  const out = [];
  let cur = null, q = null;
  for (let i = 0; i < line.length; i++) {
    const c = line[i];
    if (q === "'") { if (c === "'") q = null; else cur += c; continue; }
    if (q === '"') {
      if (c === '"') q = null;
      else if (c === "\\" && (line[i + 1] === '"' || line[i + 1] === "\\")) cur += line[++i];
      else cur += c;
      continue;
    }
    if (/\s/.test(c)) { if (cur !== null) out.push(cur); cur = null; continue; }
    cur ??= "";
    if (c === "'" || c === '"') q = c;
    else if (c === "\\" && i + 1 < line.length) cur += line[++i];
    else cur += c;
  }
  if (q) throw new Error(`unclosed ${q} quote`);
  if (cur !== null) out.push(cur);
  return out;
}

// joinArgs writes argv as one line that splitArgs reads back.
export const joinArgs = argv => argv.map(a => /^[\w@%+=:,./{}~-]+$/.test(a) ? a : `'${a.replaceAll("'", `'\\''`)}'`).join(" ");

const terminals = /^(foot|footclient|alacritty|kitty|wezterm|ghostty|konsole|gnome-terminal|kgx|xterm|st|urxvt|rio)$/;
const browsers = /^(brave|brave-browser|chromium|chrome|google-chrome(-stable)?|firefox|librewolf|vivaldi|zen|qutebrowser)$/;
const dirFlags = new Set(["-D", "--working-directory", "--directory", "--cwd", "--workdir"]);

// windowOf guesses what a launch command opens, for the column preview.
export function windowOf(argv) {
  const base = (argv[0] ?? "").split("/").pop();
  const rest = argv.slice(1);
  if (terminals.test(base)) {
    const e = rest.findIndex(a => a === "-e" || a === "--");
    if (e >= 0) return { kind: "terminal", what: rest.slice(e + 1).join(" ") };
    const d = rest.findIndex(a => dirFlags.has(a));
    const eq = rest.find(a => a.startsWith("--working-directory="));
    const dir = d >= 0 ? rest[d + 1] : eq?.split("=").slice(1).join("=");
    return { kind: "terminal", what: dir ? `shell in ${dir}` : "shell" };
  }
  if (browsers.test(base)) {
    const urls = rest.map(a => a.replace(/^--app=/, "")).filter(a => a.includes("://") || a.includes("{url}"));
    return { kind: "browser", what: urls.join(" ") || "new window" };
  }
  return { kind: "app", what: [base, ...rest].join(" ") };
}

// slug makes a template file name from its display name.
export const slug = name => name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "");

const projectList = p => (Array.isArray(p) ? p : (p ?? "").split(",")).map(s => s.trim().toUpperCase()).filter(Boolean);

// cleanTemplate is what gets saved: fields trimmed, projects a list of keys.
export function cleanTemplate(t) {
  return { id: (t.id ?? "").trim(), name: (t.name ?? "").trim(), description: (t.description ?? "").trim(),
    projects: projectList(t.projects), key_regex: (t.key_regex ?? "").trim(), launch: t.launch ?? [] };
}

export const sameTemplate = (a, b) => JSON.stringify(cleanTemplate(a)) === JSON.stringify(cleanTemplate(b));

// matchText says in words which tickets pick a template on their own.
export function matchText(t) {
  const parts = [];
  if (t.projects?.length) parts.push(`${t.projects.join(", ")} tickets`);
  if (t.key_regex) parts.push(`keys matching ${t.key_regex}`);
  return parts.join(", ") || "only when chosen";
}
