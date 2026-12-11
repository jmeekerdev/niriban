// Fake niriban state stream for headless development. Usage: node dev/fake-state.mjs <socket> [scenario]
// Scenarios: work (default), meeting, away, ai, low, nudge (work plus both prompts).
import net from "node:net";
import fs from "node:fs";

const [sockPath, scenario = "work"] = process.argv.slice(2);
const now = () => new Date().toISOString();
const t = (name, min) => ({ name, sec: min * 60 });
const today = {
  tracked_sec: 4 * 3600 + 37 * 60, meeting_sec: 55 * 60,
  contexts: [t("Terminal: niriban", 132), t("Meeting: Weekly ops sync", 55), t("Jira OPS-412", 41), t("Slack: #ops", 23), t("Claude Code: niriban (ai)", 12), t("small stuff (9)", 14)],
  tasks: [t("OPS-412", 96), t("OPS-398", 38), t("Unassigned", 143)],
  users: [t("you", 265), t("ai", 12)],
};
const current = {
  work: { label: "Terminal: niriban", task: "OPS-412", confidence: "high", sec: 47 * 60 + 12 },
  meeting: { label: "Meeting: Weekly ops sync", meeting: true, confidence: "high", sec: 18 * 60 },
  away: null,
  ai: { label: "Claude Code: niriban (ai)", user: "ai", task: "OPS-412", confidence: "high", sec: 6 * 60 },
  low: { label: "Browser", confidence: "low", sec: 3 * 60 },
  nudge: { label: "Slack: #ops", confidence: "high", sec: 2 * 60 },
}[scenario];
const ago = min => new Date(Date.now() - min * 60000).toISOString();
const prompts = scenario !== "nudge" ? undefined : [
  { id: "away:1-2", kind: "away", from: ago(27), to: ago(2), sec: 25 * 60, resume: { label: "Terminal: niriban", task: "OPS-412", sec: 96 * 60 },
    choices: [{ id: "people", label: "Drop-in / 1:1" }, { id: "meeting", label: "Meeting" }, { id: "break", label: "Break" }, { id: "ignore", label: "Ignore" }] },
  { id: "defer:7:4", kind: "defer", count: 4, task: { id: 7, key: "OPS-7", title: "Rotate the backup keys" },
    choices: [{ id: "first", label: "Do it first" }, { id: "drop", label: "Drop" }, { id: "keep", label: "Keep" },
      { id: "later", label: "Later" }, { id: "today", label: "Not today" }] },
  { id: "untasked:1", kind: "untasked", from: ago(25), sec: 25 * 60,
    choices: [{ id: "task:OPS-412", label: "OPS-412" }, { id: "task:OPS-7", label: "OPS-7" }, { id: "fix", label: "Something else", open: "day" },
      { id: "ignore", label: "Not task work" }, { id: "rule", label: "Make a rule", open: "rules?app_id=firefox&label=Web%3A+wiki.corp" },
      { id: "later", label: "Later" }, { id: "today", label: "Not today" }] },
];
const state = () => ({ at: now(), day: now().slice(0, 10), current: current ? { ...current, since: now() } : null, today, prompts });

try { fs.unlinkSync(sockPath); } catch {}
fs.mkdirSync(sockPath.replace(/\/[^/]+$/, ""), { recursive: true });
net.createServer(s => { s.write(JSON.stringify(state()) + "\n"); s.on("error", () => {}); }).listen(sockPath);
