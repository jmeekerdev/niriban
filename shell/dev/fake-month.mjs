// Prints plausible day totals for a month (as `niriban month -json YYYY-MM`), up to today; weekends are mostly off.
const month = process.argv[2];
const [y, m] = month.split("-").map(Number);
const pad = n => String(n).padStart(2, "0");
const days = [];
for (let d = new Date(y, m - 1, 1); d.getMonth() === m - 1 && d <= new Date(); d.setDate(d.getDate() + 1)) {
  const n = d.getDate(), weekend = d.getDay() % 6 === 0;
  const min = weekend ? (n % 4 ? 0 : 70) : 60 + (n * 137) % 420;
  const meeting = min > 150 && n % 3 ? 55 : 0;
  const t = (name, part) => ({ name, sec: Math.round(min * part) * 60 });
  days.push({ day: `${month}-${pad(n)}`, tracked_sec: min * 60, meeting_sec: meeting * 60, people_sec: 0,
    contexts: min ? [t("Terminal: niriban", 0.5), t("Jira OPS-412", 0.2), t("Web: docs.niri", 0.1)] : [],
    tasks: min ? [t("OPS-412", 0.6), t("OPS-398", 0.15)] : [] });
}
console.log(JSON.stringify({ month, days }));
