import { test } from "node:test";
import assert from "node:assert/strict";
import { hhmm, parseHHMM, resolveTime, startArgs, addArgs } from "../lib/track.mjs";

const seg = "2026-12-08T13:05:42.120-07:00";

test("hhmm is always 24-hour for editing", () => {
  assert.equal(hhmm(new Date(2026, 11, 8, 9, 5)), "09:05");
  assert.equal(hhmm(new Date(2026, 11, 8, 21, 40)), "21:40");
});

test("parseHHMM accepts 24-hour and am/pm", () => {
  assert.deepEqual(parseHHMM("9:05"), { h: 9, m: 5 });
  assert.deepEqual(parseHHMM(" 13:40 "), { h: 13, m: 40 });
  assert.deepEqual(parseHHMM("1:40 pm"), { h: 13, m: 40 });
  assert.deepEqual(parseHHMM("12:10am"), { h: 0, m: 10 });
  assert.equal(parseHHMM("25:00"), null);
  assert.equal(parseHHMM("noon"), null);
  assert.equal(parseHHMM(""), null);
});

test("resolveTime keeps an untouched segment edge exact", () => {
  assert.equal(resolveTime(hhmm(new Date(seg)), seg, new Date(seg)), seg);
});

test("resolveTime puts an edited time on the given day", () => {
  assert.equal(resolveTime("14:30", seg, new Date(2026, 11, 8, 13)), "2026-12-08 14:30");
  assert.equal(resolveTime("7:05 pm", null, new Date(2026, 0, 2)), "2026-01-02 19:05");
  assert.equal(resolveTime("later", null, new Date()), null);
});

test("startArgs and addArgs end flags before the label", () => {
  assert.deepEqual(startArgs({ label: "-weird", task: "OPS-1", meeting: true }),
    ["start", "-task", "OPS-1", "-meeting", "--", "-weird"]);
  assert.deepEqual(startArgs({ label: "Review", task: "", meeting: false }), ["start", "--", "Review"]);
  assert.deepEqual(addArgs({ label: "Call", task: "", meeting: false, ignore: false, from: "a", to: "b" }),
    ["add", "-from", "a", "-to", "b", "--", "Call"]);
  assert.deepEqual(addArgs({ label: "", task: "", meeting: false, ignore: true, from: "a", to: "b" }),
    ["add", "-from", "a", "-to", "b", "-ignore", "--"]);
});
