// Fake niriban state stream for headless development. Usage: node dev/fake-state.mjs <socket> [scenario]
// Scenarios: work (default), meeting, away, ai, low.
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
}[scenario];
const state = () => ({ at: now(), day: now().slice(0, 10), current: current ? { ...current, since: now() } : null, today });

try { fs.unlinkSync(sockPath); } catch {}
fs.mkdirSync(sockPath.replace(/\/[^/]+$/, ""), { recursive: true });
net.createServer(s => { s.write(JSON.stringify(state()) + "\n"); s.on("error", () => {}); }).listen(sockPath);
