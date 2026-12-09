import { test } from "node:test";
import assert from "node:assert/strict";
import { pickNetworks, listKey } from "../lib/network.mjs";

const n = (name, signalStrength, extra) => Object.assign({ name, signalStrength, connected: false, known: false }, extra);

test("pickNetworks puts connected, then saved, then strongest first, and caps the list", () => {
  const all = [n("weak", 10), n("", 99), n("saved", 20, { known: true }), n("strong", 90), n("mine", 5, { connected: true })];
  assert.deepEqual(pickNetworks(all, 3).map(x => x.name), ["mine", "saved", "strong"]);
  assert.deepEqual(pickNetworks(all, 10).map(x => x.name), ["mine", "saved", "strong", "weak"]);
});

test("listKey changes only when the order does", () => {
  const a = [n("x", 50), n("y", 40)];
  assert.equal(listKey(a), listKey([n("x", 60), n("y", 30)]));
  assert.notEqual(listKey(a), listKey([n("y", 40), n("x", 50)]));
});
