import { test } from "node:test";
import assert from "node:assert/strict";
import { escapeRe, fromWindow, fromQuery, describe, clean, same, moveRule, matchedBy } from "../static/lib/rules.mjs";

test("escapeRe makes text match itself", () => {
  assert.equal(escapeRe("a.b (c)?*+[x]{1}|^$\\/"), "a\\.b \\(c\\)\\?\\*\\+\\[x\\]\\{1\\}\\|\\^\\$\\\\/");
  assert.ok(new RegExp(escapeRe("Pull Request #42 · acme/infra")).test("Fix · Pull Request #42 · acme/infra"));
});

test("a tab becomes a rule on its site and first folder", () => {
  const r = fromWindow({ app_id: "brave-browser", url: "https://wiki.corp/ops/runbooks/backups", title: "Backups" }, "Web: wiki.corp");
  assert.deepEqual(r, { app_id: "", url: "^https://wiki\\.corp/ops/", title: "", label: "Web: wiki.corp", task: "", ignore: false });
  assert.equal(fromWindow({ app_id: "b", url: "https://bank.example/", title: "Bank" }, "x").url, "^https://bank\\.example/");
});

test("an app becomes a rule on its exact app id", () => {
  const r = fromWindow({ app_id: "org.gnome.Nautilus", title: "Downloads" }, "App: org.gnome.Nautilus");
  assert.equal(r.app_id, "^org\\.gnome\\.Nautilus$");
  assert.equal(r.url, "");
});

test("describe reads a rule as a sentence", () => {
  assert.equal(describe({ url: "^https://wiki", title: "Run(book)", label: "Wiki: $1", task: "OPS-1" }),
    "url ~ ^https://wiki, title ~ Run(book) → Wiki: $1 [OPS-1]");
  assert.equal(describe({ app_id: "keepassxc", ignore: true }), "app ~ keepassxc → ignore");
  assert.equal(describe({ title: "x" }), "title ~ x → (keeps its label)");
});

test("clean trims fields and drops the label of an ignore rule", () => {
  assert.deepEqual(clean({ app_id: " a ", url: "", title: "", label: " L ", task: " ops-1 ", ignore: false }),
    { app_id: "a", url: "", title: "", label: "L", task: "OPS-1", ignore: false });
  assert.deepEqual(clean({ app_id: "a", label: "L", task: "T", ignore: true }),
    { app_id: "a", url: "", title: "", label: "", task: "", ignore: true });
});

test("same compares lists of rules by their cleaned fields", () => {
  const a = [{ app_id: "a", url: "", title: "", label: "", task: "", ignore: false }];
  assert.ok(same(a, [{ app_id: "a" }]));
  assert.ok(!same(a, [{ app_id: "b" }]));
  assert.ok(!same(a, []));
});

test("moveRule keeps the list and clamps", () => {
  assert.deepEqual(moveRule(["a", "b", "c"], 0, 1), ["b", "a", "c"]);
  assert.deepEqual(moveRule(["a", "b", "c"], 2, 1), ["a", "c", "b"]);
  assert.deepEqual(moveRule(["a", "b"], 0, -1), ["a", "b"]);
});

test("matchedBy picks the windows an editable rule decides", () => {
  const ws = [{ title: "a", rule: { fixed: false, index: 1 } }, { title: "b", rule: { fixed: true, index: 1 } }, { title: "c" }];
  assert.deepEqual(matchedBy(ws, 1).map(w => w.title), ["a"]);
});

test("a check-in's link drafts a rule for the window it names", () => {
  const r = fromQuery("app_id=firefox&label=Web%3A+wiki.corp&url=https%3A%2F%2Fwiki.corp%2Fops%2Fa+b");
  assert.deepEqual(r, { app_id: "", url: "^https://wiki\\.corp/ops/", title: "", label: "Web: wiki.corp", task: "", ignore: false });
  assert.equal(fromQuery("app_id=thunderbird&label=App%3A+Mail").app_id, "^thunderbird$");
  assert.equal(fromQuery(""), null);
  assert.equal(fromQuery("label=x"), null);
  assert.equal(fromQuery("app_id=firefox&url=not%20a%20url"), null);
});
