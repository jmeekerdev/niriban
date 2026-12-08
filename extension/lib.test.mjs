import { test } from "node:test";
import assert from "node:assert/strict";
import { stripURL, isIgnored, parseIgnore, tabEvent, enqueue, allowInteraction, setCapture, dropTab, MAX_QUEUE } from "./lib.js";

test("stripURL drops credentials, query and fragment", () => {
  assert.equal(stripURL(`https://${["user", "placeholder"].join(":")}@app.example.com/client/T1?x=1#y`), "https://app.example.com/client/T1");
  assert.equal(stripURL("chrome://settings/"), "chrome:");
  assert.equal(stripURL("not a url"), "");
});

test("ignore list matches domains and subdomains only", () => {
  const ignore = parseIgnore("MyBank.com  # personal\n\n example.org");
  assert.deepEqual(ignore, ["mybank.com", "example.org"]);
  assert.ok(isIgnored("https://login.mybank.com/x", ignore));
  assert.ok(!isIgnored("https://notmybank.com/", ignore));
});

test("tabEvent skips incognito and ignored tabs", () => {
  const tab = { id: 3, windowId: 1, url: "https://jira.example.com/browse/PROJ-1?a=b", title: "PROJ-1", audible: false };
  const ev = tabEvent("tab", tab, []);
  assert.equal(ev.data.url, "https://jira.example.com/browse/PROJ-1");
  assert.deepEqual(Object.keys(ev.data).sort(), ["audible", "tab_id", "title", "url", "window_id"]);
  assert.equal(tabEvent("tab", { ...tab, incognito: true }, []), null);
  assert.equal(tabEvent("tab", tab, ["example.com"]), null);
});

test("queue is bounded and interaction is throttled per tab", () => {
  const q = [];
  for (let i = 0; i < MAX_QUEUE + 5; i++) enqueue(q, { i });
  assert.equal(q.length, MAX_QUEUE);
  assert.equal(q[0].i, 5);
  const last = new Map();
  assert.ok(allowInteraction(last, 1, 0));
  assert.ok(!allowInteraction(last, 1, 19999));
  assert.ok(allowInteraction(last, 2, 19999));
  assert.ok(allowInteraction(last, 1, 20000));
});

test("capture state flips per tab across frames", () => {
  const state = {};
  assert.equal(setCapture(state, 4, 0, true), true);
  assert.equal(setCapture(state, 4, 9, true), null);
  assert.equal(setCapture(state, 4, 0, false), null);
  assert.equal(setCapture(state, 4, 9, false), false);
  assert.equal(setCapture(state, 4, 9, false), null);
  assert.deepEqual(state, {});
  setCapture(state, 5, 0, true);
  assert.ok(dropTab(state, 5));
  assert.ok(!dropTab(state, 5));
});
