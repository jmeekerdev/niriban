// Rule editor logic: rules relabel or ignore windows; patterns are Go regular expressions, all given must match.

const fields = ["app_id", "url", "title", "label", "task"];

// escapeRe makes text match itself literally.
export const escapeRe = s => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// fromWindow drafts a rule for a window seen in the day: a tab by its site and first folder, an app by its id.
export function fromWindow(seen, label) {
  const r = { app_id: "", url: "", title: "", label: label ?? "", task: "", ignore: false };
  if (seen.url) {
    const u = new URL(seen.url);
    const parts = u.pathname.split("/").filter(Boolean);
    r.url = "^" + escapeRe(u.origin + "/" + (parts.length > 1 ? parts[0] + "/" : ""));
  } else r.app_id = "^" + escapeRe(seen.app_id) + "$";
  return r;
}

// fromQuery drafts a rule from a check-in's link (#rules?app_id=…&url=…&label=…), or null if it names no window.
export function fromQuery(q) {
  const p = new URLSearchParams(q);
  const seen = { app_id: p.get("app_id") ?? "", url: p.get("url") ?? "" };
  if (!seen.app_id || (seen.url && !URL.canParse(seen.url))) return null;
  return fromWindow(seen, p.get("label") ?? "");
}

// describe reads a rule in one line.
export function describe(r) {
  const when = [["app", r.app_id], ["url", r.url], ["title", r.title]].filter(([, p]) => p).map(([k, p]) => `${k} ~ ${p}`).join(", ");
  const then = r.ignore ? "ignore" : [r.label, r.task && `[${r.task}]`].filter(Boolean).join(" ") || "(keeps its label)";
  return `${when} → ${then}`;
}

// clean trims every field; an ignore rule credits nothing, so it has no label or task.
export function clean(r) {
  const out = Object.fromEntries(fields.map(k => [k, (r[k] ?? "").trim()]));
  out.task = out.task.toUpperCase();
  out.ignore = !!r.ignore;
  if (out.ignore) out.label = out.task = "";
  return out;
}

export const same = (a, b) => a.length === b.length && a.every((r, i) => JSON.stringify(clean(r)) === JSON.stringify(clean(b[i])));

// moveRule moves item i to position j, if j is in range.
export function moveRule(list, i, j) {
  if (j < 0 || j >= list.length) return list;
  const out = list.slice();
  out.splice(j, 0, ...out.splice(i, 1));
  return out;
}

// matchedBy lists the preview windows that editable rule i decides.
export const matchedBy = (windows, i) => windows.filter(w => w.rule && !w.rule.fixed && w.rule.index === i);
