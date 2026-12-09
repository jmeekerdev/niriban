// Turns `niriban worklog -json` into editable rows for the sidebar's Worklog card, and back.

export function draftArgs(day) {
  return ["worklog", "-json", "-date", day];
}

// status is what posting the row would do: new, changed, remove; or nothing: logged, empty, error.
export function status(e) {
  if (e.error) return "error";
  const l = e.logged;
  if (!l) return e.seconds > 0 ? "new" : "empty";
  if (e.seconds === 0) return "remove";
  return l.seconds === e.seconds && l.comment === e.comment.trim() ? "logged" : "changed";
}

const changes = new Set(["new", "changed", "remove"]);

export function toRows(review) {
  return (review?.entries ?? []).map(e => Object.assign({}, e, { include: changes.has(status(e)) }));
}

export function pending(rows) {
  return rows.filter(r => r.include && changes.has(status(r)));
}

export function payload(date, rows) {
  const entries = pending(rows).map(r => ({ key: r.key, started: r.started, seconds: r.seconds, comment: r.comment.trim() }));
  return JSON.stringify({ date, entries });
}

// adjust moves seconds to the next multiple of step up or down; 15m when the step is unknown.
export function adjust(seconds, dir, step) {
  const s = step > 0 ? step : 900;
  const next = dir > 0 ? Math.floor(seconds / s) + 1 : Math.ceil(seconds / s) - 1;
  return Math.max(0, next * s);
}

const words = { created: "logged", updated: "updated", deleted: "removed" };

export function resultText(results) {
  const counts = {}, failed = [];
  for (const r of results) {
    if (r.error) failed.push(`${r.key}: ${r.error}`);
    else if (words[r.action]) counts[words[r.action]] = (counts[words[r.action]] ?? 0) + 1;
  }
  const parts = Object.entries(counts).map(([w, n]) => `${n} ${w}`).join(", ");
  return [parts, ...failed].filter(Boolean).join(" · ") || "Nothing to change";
}
