import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

class FakeTrack extends EventTarget {
  readyState = "live";
  stop() {
    this.readyState = "ended";
  }
  clone() {
    return new this.constructor();
  }
}

// Runs media.js against fake media APIs and records every niriban:media event it dispatches.
function load() {
  const Track = class extends FakeTrack {}; // fresh prototype per page, as media.js patches it
  const win = new EventTarget();
  const seen = [];
  win.addEventListener("niriban:media", (e) => seen.push(e.detail));
  const md = {
    getUserMedia: async () => {
      const tracks = [new Track(), new Track()];
      return { getTracks: () => tracks };
    },
  };
  let tick;
  const ctx = vm.createContext({
    navigator: { mediaDevices: md },
    MediaStreamTrack: Track,
    CustomEvent,
    dispatchEvent: (e) => win.dispatchEvent(e),
    setInterval: (fn) => (tick = fn),
  });
  vm.runInContext(readFileSync(new URL("./media.js", import.meta.url), "utf8"), ctx);
  return { md, seen, tick: () => tick() };
}

test("reports capturing until every captured track has stopped", async () => {
  const { md, seen } = load();
  const [a, b] = (await md.getUserMedia({ audio: true, video: true })).getTracks();
  assert.deepEqual(seen, [true]);
  a.stop();
  assert.deepEqual(seen, [true]);
  b.stop();
  assert.deepEqual(seen, [true, false]);
});

test("clones of captured tracks keep the page capturing", async () => {
  const { md, seen } = load();
  const tracks = (await md.getUserMedia({ audio: true })).getTracks();
  const copy = tracks[0].clone();
  tracks.forEach((t) => t.stop());
  assert.deepEqual(seen, [true]);
  copy.stop();
  assert.deepEqual(seen, [true, false]);
});

test("tracks ended by the browser are noticed", async () => {
  const { md, seen, tick } = load();
  const tracks = (await md.getUserMedia({ audio: true })).getTracks();
  tracks[0].readyState = "ended";
  tracks[0].dispatchEvent(new Event("ended"));
  assert.deepEqual(seen, [true]);
  tracks[1].readyState = "ended";
  tick();
  assert.deepEqual(seen, [true, false]);
});
