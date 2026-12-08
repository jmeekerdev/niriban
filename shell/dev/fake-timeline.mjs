// Prints a plausible day of timeline segments (as `niriban timeline -json`), ending now.
const end = Date.now();
const plan = [
  ["Slack: #ops", 14], ["Terminal: niriban", 52, "OPS-412"], ["Jira OPS-412", 18, "OPS-412"], [null, 9],
  ["Meeting: Weekly ops sync", 55, "", true], ["Web: docs.niri", 11], ["Terminal: niriban", 38, "OPS-412"], [null, 42],
  ["Slack: #ops", 9], ["Claude Code: niriban (ai)", 12, "OPS-412", false, "ai"], ["Jira OPS-398", 23, "OPS-398"],
  ["Browser", 4, "", false, "", "low"], ["Terminal: niriban", 47, "OPS-412"],
];
let t = end - plan.reduce((s, p) => s + p[1], 0) * 60000;
const out = [];
for (const [label, min, task, meeting, user, conf] of plan) {
  const start = t;
  t += min * 60000;
  if (!label) continue;
  out.push({ start: new Date(start).toISOString(), end: new Date(t).toISOString(), sec: min * 60, label, task: task || undefined,
    user: user || undefined, meeting: meeting || undefined, confidence: conf || "high" });
}
console.log(JSON.stringify(out));
