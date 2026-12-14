import { test } from "node:test";
import assert from "node:assert/strict";
import { pickNetworks, sameNetworks } from "../lib/network.mjs";

const n = (name, signalStrength, extra) => Object.assign({ name, signalStrength, connected: false, known: false }, extra);

test("pickNetworks puts connected, then saved, then strongest first, and caps the list", () => {
  const all = [n("weak", 10), n("", 99), n("saved", 20, { known: true }), n("strong", 90), n("mine", 5, { connected: true })];
  assert.deepEqual(pickNetworks(all, 3).map(x => x.name), ["mine", "saved", "strong"]);
  assert.deepEqual(pickNetworks(all, 10).map(x => x.name), ["mine", "saved", "strong", "weak"]);
});

test("sameNetworks keeps a list of the same networks in the same order", () => {
  const x = n("x", 50), y = n("y", 40);
  assert.ok(sameNetworks([x, y], [x, y]));
  assert.ok(!sameNetworks([x, y], [y, x]));
  assert.ok(!sameNetworks([x, y], [x]));
});

test("sameNetworks replaces a network that was destroyed and recreated under the same name", () => {
  const x = n("x", 50);
  assert.ok(!sameNetworks([x], [n("x", 50)]));
  assert.ok(!sameNetworks([null], [x]), "a destroyed network reads as null");
});
