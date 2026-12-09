import { test } from "node:test";
import assert from "node:assert/strict";
import { project, createArgs, searchArgs, issueLabel, parseJSON, followUps } from "../lib/jira.mjs";

test("project prefers the shell setting, upper-cased, then the config default", () => {
  assert.equal(project(" web ", "OPS"), "WEB");
  assert.equal(project("", "OPS"), "OPS");
  assert.equal(project("", ""), "");
});

test("createArgs passes the summary after -- so it can start with a dash", () => {
  assert.deepEqual(createArgs("-1 fix", "OPS"), ["jira", "create", "-json", "-project", "OPS", "--", "-1 fix"]);
  assert.deepEqual(createArgs("Fix", ""), ["jira", "create", "-json", "--", "Fix"]);
});

test("searchArgs lists your tickets for an empty query", () => {
  assert.deepEqual(searchArgs("  "), ["jira", "mine", "-json"]);
  assert.deepEqual(searchArgs(" backups "), ["jira", "search", "-json", "--", "backups"]);
});

test("issueLabel names the timer after the ticket", () => {
  assert.equal(issueLabel({ key: "OPS-1", summary: "Rotate backups" }), "Rotate backups");
  assert.equal(issueLabel({ key: "OPS-1", summary: "" }), "OPS-1");
});

test("parseJSON falls back on bad output", () => {
  assert.deepEqual(parseJSON('[{"key":"A-1"}]', []), [{ key: "A-1" }]);
  assert.deepEqual(parseJSON("oops", []), []);
});

test("followUps opens the workspace and starts or adds tracked time on the new ticket", () => {
  const issue = { key: "OPS-13", summary: "Fix" };
  assert.deepEqual(followUps({ open: true }, issue), [["jira", "open", "--", "OPS-13"]]);
  assert.deepEqual(followUps({ track: { label: "Fix", meeting: false } }, issue),
    [["track", "start", "-task", "OPS-13", "--", "Fix"]]);
  assert.deepEqual(followUps({ track: { label: "Fix", from: "09:00", to: "10:00" } }, issue),
    [["track", "add", "-from", "09:00", "-to", "10:00", "-task", "OPS-13", "--", "Fix"]]);
  assert.deepEqual(followUps(null, issue), []);
});
