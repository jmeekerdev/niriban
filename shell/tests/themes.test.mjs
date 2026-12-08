import { test } from "node:test";
import assert from "node:assert/strict";
import { themes, keys, contrast } from "../lib/themes.mjs";

test("every theme defines every colour as #rrggbb", () => {
  for (const [name, t] of Object.entries(themes)) {
    for (const k of keys) assert.match(t[k] ?? "", /^#[0-9a-f]{6}$/, `${name}.${k}`);
  }
});

test("text stays readable on every surface (WCAG)", () => {
  for (const [name, t] of Object.entries(themes)) {
    for (const bg of ["base", "surface", "surfaceHi"]) {
      assert.ok(contrast(t.text, t[bg]) >= 7, `${name} text/${bg} ${contrast(t.text, t[bg]).toFixed(2)}`);
      assert.ok(contrast(t.subtext, t[bg]) >= 4.5, `${name} subtext/${bg} ${contrast(t.subtext, t[bg]).toFixed(2)}`);
    }
    for (const k of ["muted", "accent", "accent2", "good", "warn", "bad", "info"]) {
      assert.ok(contrast(t[k], t.base) >= 3, `${name} ${k}/base ${contrast(t[k], t.base).toFixed(2)}`);
    }
    assert.ok(contrast(t.onAccent, t.accent) >= 4.5, `${name} onAccent ${contrast(t.onAccent, t.accent).toFixed(2)}`);
  }
});
