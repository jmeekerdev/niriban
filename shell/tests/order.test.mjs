import { test } from "node:test";
import assert from "node:assert/strict";
import { arrange, move, slot, shift } from "../lib/order.mjs";

const keys = ["day", "now", "jira", "recent"];

test("no saved order keeps the default", () => {
  assert.deepEqual(arrange([], keys), keys);
  assert.deepEqual(arrange(undefined, keys), keys);
});

test("a saved order wins, dropping keys that no longer exist", () => {
  assert.deepEqual(arrange(["recent", "gone", "day", "now", "jira"], keys), ["recent", "day", "now", "jira"]);
});

test("a card added since the order was saved goes after its default neighbour", () => {
  assert.deepEqual(arrange(["recent", "day", "now"], keys), ["recent", "day", "now", "jira"]);
  assert.deepEqual(arrange(["now", "recent"], keys), ["day", "now", "jira", "recent"]);
});

test("duplicates in a saved order count once", () => {
  assert.deepEqual(arrange(["now", "now", "day", "jira", "recent"], keys), ["now", "day", "jira", "recent"]);
});

test("move takes an item out and puts it at the index it lands on", () => {
  assert.deepEqual(move(keys, 0, 2), ["now", "jira", "day", "recent"]);
  assert.deepEqual(move(keys, 3, 0), ["recent", "day", "now", "jira"]);
  assert.deepEqual(move(keys, 1, 1), keys);
});

test("slot counts the other items whose middle the dragged one has passed", () => {
  const mids = [50, 150, 250, 350];
  assert.equal(slot(mids, 0, 60), 0);
  assert.equal(slot(mids, 0, 160), 1);
  assert.equal(slot(mids, 0, 400), 3);
  assert.equal(slot(mids, 3, 10), 0);
  assert.equal(slot(mids, 3, 200), 2);
});

test("shift moves the items between the two slots out of the way", () => {
  assert.deepEqual([0, 1, 2, 3].map(i => shift(i, 0, 2)), [0, -1, -1, 0]);
  assert.deepEqual([0, 1, 2, 3].map(i => shift(i, 3, 1)), [0, 1, 1, 0]);
  assert.deepEqual([0, 1, 2, 3].map(i => shift(i, 1, 1)), [0, 0, 0, 0]);
});
