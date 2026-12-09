// Builds `niriban jira` arguments for the sidebar's Jira card and the track form.
import { startArgs, addArgs } from "./track.mjs";

export function project(setting, configDefault) {
  return (setting ?? "").trim().toUpperCase() || configDefault || "";
}

export function createArgs(summary, proj) {
  return ["jira", "create", "-json", ...(proj ? ["-project", proj] : []), "--", summary];
}

export function searchArgs(q) {
  const text = q.trim();
  return text ? ["jira", "search", "-json", "--", text] : ["jira", "mine", "-json"];
}

export function issueLabel(issue) {
  return issue.summary || issue.key;
}

export function parseJSON(text, fallback) {
  try {
    return JSON.parse(text);
  } catch (e) {
    return fallback;
  }
}

// followUps turns what to do once a ticket exists ({open, track}) into niriban argument lists.
export function followUps(then, issue) {
  const out = [];
  if (then?.open) out.push(["jira", "open", "--", issue.key]);
  const t = then?.track;
  if (t) {
    const f = Object.assign({}, t, { task: issue.key });
    out.push(t.from ? ["track", ...addArgs(f)] : ["track", ...startArgs(f)]);
  }
  return out;
}
