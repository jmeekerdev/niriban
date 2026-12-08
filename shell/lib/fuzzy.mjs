// Small fuzzy matcher for the launcher: subsequence match with bonuses for prefixes, word starts and runs.

export function score(query, text) {
  const q = query.toLowerCase(), t = text.toLowerCase();
  if (!q) return 0;
  let s = 0, ti = 0, run = 0;
  for (const ch of q) {
    const at = t.indexOf(ch, ti);
    if (at < 0) return -1;
    const wordStart = at === 0 || /[\s\-_.]/.test(t[at - 1]);
    run = at === ti ? run + 1 : 0;
    s += 1 + (wordStart ? 8 : 0) + run * 3 - Math.min(at - ti, 5) * 0.5;
    ti = at + 1;
  }
  if (t.startsWith(q)) s += 20;
  return s - t.length * 0.05;
}

export function rank(query, items, key) {
  return items.map(it => [score(query, key(it)), it]).filter(([s]) => s >= 0)
    .sort((a, b) => b[0] - a[0]).map(([, it]) => it);
}
