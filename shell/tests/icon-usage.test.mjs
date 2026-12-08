import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";
import { icons } from "../lib/icons.mjs";

const root = new URL("..", import.meta.url).pathname;
function qmlFiles(dir) {
  return readdirSync(dir).flatMap(f => {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) return f === "dev" || f === "tests" ? [] : qmlFiles(p);
    return p.endsWith(".qml") ? [p] : [];
  });
}

test("every literal icon name used in QML exists", () => {
  const missing = [];
  for (const f of qmlFiles(root)) {
    // icon: "x" anywhere, name: "x" only inside Icon { } (other types have their own names).
    const src = readFileSync(f, "utf8");
    const iconBodies = [...src.matchAll(/\bIcon\s*\{([^{}]*)\}/g)].map(b => b[1]).join("\n");
    const uses = [...src.matchAll(/\bicon\s*:\s*([^;\n},]*)/g), ...iconBodies.matchAll(/\bname\s*:\s*([^;\n},]*)/g)];
    for (const m of uses) {
      // Drop comparisons, call arguments and "prefix-" + n concatenations; what's left feeds the icon.
      const expr = m[1].replace(/[=!]==\s*"[^"]*"/g, "").replace(/\([^()]*\)/g, "");
      for (const q of expr.matchAll(/"([a-z][a-z0-9-]*[a-z0-9])"(?!\s*\+)/g)) {
        if (!(q[1] in icons)) missing.push(`${f.slice(root.length)}: ${q[1]}`);
      }
    }
  }
  assert.deepEqual(missing, []);
});
