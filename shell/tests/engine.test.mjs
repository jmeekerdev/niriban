import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";

// Quickshell runs lib/*.mjs on Qt's V4 engine, which lacks some newer JavaScript (probed on Qt 6.12).
const banned = [/\?\?=/, /\|\|=/, /&&=/, /Object\.fromEntries/, /\.flat\(/, /\.flatMap\(/, /\.at\(/, /\.replaceAll\(/, /\.findLast/, /structuredClone/];

// objectSpread finds `...` directly inside braces: object spread or rest, both unsupported.
function objectSpread(src) {
  const stack = [];
  for (let i = 0; i < src.length; i++) {
    const c = src[i];
    if (c === "/" && src[i + 1] === "/") { i = src.indexOf("\n", i); if (i < 0) break; continue; }
    if (c === '"' || c === "'" || c === "`") {
      for (i++; i < src.length && src[i] !== c; i++) if (src[i] === "\\") i++;
      continue;
    }
    if ("{[(".includes(c)) stack.push(c);
    else if ("}])".includes(c)) stack.pop();
    else if (src.startsWith("...", i) && stack[stack.length - 1] === "{") return src.slice(Math.max(0, i - 30), i + 10);
  }
  return null;
}

const dir = path.join(import.meta.dirname, "..", "lib");
for (const f of fs.readdirSync(dir).filter(f => f.endsWith(".mjs"))) {
  test(`lib/${f} uses only what Qt's JavaScript engine supports`, () => {
    const src = fs.readFileSync(path.join(dir, f), "utf8");
    for (const re of banned) assert.doesNotMatch(src, re);
    assert.equal(objectSpread(src), null);
  });
}
