import { test } from "node:test";
import assert from "node:assert/strict";
import { splitArgs, joinArgs, windowOf, slug, cleanTemplate, sameTemplate, matchText } from "../static/lib/templates.mjs";

test("splitArgs splits like a shell, with quotes and escapes", () => {
  assert.deepEqual(splitArgs(`foot -D {dir} -e ssh {key}`), ["foot", "-D", "{dir}", "-e", "ssh", "{key}"]);
  assert.deepEqual(splitArgs(`sh -c 'cd "{dir}" && exec $SHELL'`), ["sh", "-c", `cd "{dir}" && exec $SHELL`]);
  assert.deepEqual(splitArgs(`a "b \\"c\\" d" e\\ f ''`), ["a", `b "c" d`, "e f", ""]);
  assert.deepEqual(splitArgs("   "), []);
  assert.throws(() => splitArgs(`a 'b`), /quote/);
});

test("joinArgs quotes only what needs it and round-trips", () => {
  const argv = ["alacritty", "--working-directory", "{dir}", "-e", "sh", "-c", `cd '{dir}' && exec "$SHELL" -l`, ""];
  const line = joinArgs(argv);
  assert.equal(line.split(" ").slice(0, 3).join(" "), "alacritty --working-directory {dir}");
  assert.deepEqual(splitArgs(line), argv);
});

test("windowOf guesses what a command opens", () => {
  assert.deepEqual(windowOf(["brave", "--new-window", "https://x/browse/OPS-1"]), { kind: "browser", what: "https://x/browse/OPS-1" });
  assert.deepEqual(windowOf(["foot", "-D", "/w/OPS-1"]), { kind: "terminal", what: "shell in /w/OPS-1" });
  assert.deepEqual(windowOf(["foot", "-e", "ssh", "db-03"]), { kind: "terminal", what: "ssh db-03" });
  assert.deepEqual(windowOf(["alacritty", "--working-directory", "/w", "-e", "sudo", "-iu", "claude", "--", "sh"]), { kind: "terminal", what: "sudo -iu claude -- sh" });
  assert.deepEqual(windowOf(["/usr/bin/remmina", "-c", "x.rdp"]), { kind: "app", what: "remmina -c x.rdp" });
});

test("slug makes a file name from a template's name", () => {
  assert.equal(slug("DB maintenance: prod!"), "db-maintenance-prod");
  assert.equal(slug("  "), "");
});

test("cleanTemplate trims and splits projects", () => {
  assert.deepEqual(cleanTemplate({ id: " db ", name: " DB ", description: "", projects: "ops, infra ,", key_regex: " ^OPS- ", launch: [["foot"]] }),
    { id: "db", name: "DB", description: "", projects: ["OPS", "INFRA"], key_regex: "^OPS-", launch: [["foot"]] });
  assert.ok(sameTemplate({ id: "a", name: "A", projects: ["OPS"], launch: [["x"]] }, { id: "a", name: "A ", projects: "ops", launch: [["x"]] }));
  assert.ok(!sameTemplate({ id: "a", name: "A", launch: [["x"]] }, { id: "a", name: "A", launch: [["y"]] }));
});

test("matchText says which tickets use a template", () => {
  assert.equal(matchText({ projects: ["OPS", "INFRA"], key_regex: "" }), "OPS, INFRA tickets");
  assert.equal(matchText({ projects: [], key_regex: "^WEB-" }), "keys matching ^WEB-");
  assert.equal(matchText({ projects: ["OPS"], key_regex: "^WEB-" }), "OPS tickets, keys matching ^WEB-");
  assert.equal(matchText({ projects: [], key_regex: "" }), "only when chosen");
});
