import { test } from "node:test";
import assert from "node:assert/strict";
import { score, rank } from "../lib/fuzzy.mjs";

test("non-matches score -1, empty query matches everything", () => {
  assert.equal(score("xyz", "Firefox"), -1);
  assert.ok(score("", "Firefox") >= 0);
});

test("prefix and word starts beat scattered letters", () => {
  assert.ok(score("fi", "Firefox") > score("fi", "Profile Manager"));
  assert.ok(score("vsc", "Visual Studio Code") > score("vsc", "Ovscan tool"));
});

test("rank orders by score and drops non-matches", () => {
  const apps = ["Files", "Firefox", "Kitty", "Settings"];
  assert.deepEqual(rank("fi", apps, a => a), ["Files", "Firefox"]);
});
