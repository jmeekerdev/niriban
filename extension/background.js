import { DEFAULTS, FLUSH_MS, MAX_QUEUE, tabEvent, simpleEvent, enqueue, allowInteraction, setCapture, dropTab } from "./lib.js";

let settings = { ...DEFAULTS };
let queue = [];
let timer = null;
const lastInteraction = new Map();

const ready = chrome.storage.local.get(DEFAULTS).then((s) => (settings = s));
chrome.storage.onChanged.addListener(async () => {
  settings = await chrome.storage.local.get(DEFAULTS);
});

function push(ev) {
  enqueue(queue, ev);
  if (!timer) timer = setTimeout(flush, FLUSH_MS);
}

async function flush() {
  timer = null;
  await ready;
  if (!queue.length || !settings.token) return;
  const batch = queue;
  queue = [];
  try {
    const resp = await fetch(`http://127.0.0.1:${settings.port}/v1/events`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: `Bearer ${settings.token}` },
      body: JSON.stringify({ events: batch }),
    });
    if (resp.status >= 500) throw new Error(resp.status);
  } catch {
    queue = batch.concat(queue).slice(-MAX_QUEUE); // daemon down: keep the newest and retry later
    timer = setTimeout(flush, FLUSH_MS * 5);
  }
}

async function reportTab(kind, tabId) {
  await ready;
  try {
    push(tabEvent(kind, await chrome.tabs.get(tabId), settings.ignore));
  } catch {
    /* tab already closed */
  }
}

chrome.tabs.onActivated.addListener(({ tabId }) => reportTab("tab", tabId));

chrome.tabs.onUpdated.addListener(async (tabId, change, tab) => {
  await ready;
  if ("audible" in change) push(tabEvent("audible", tab, settings.ignore));
  if (tab.active && (change.url || change.title)) push(tabEvent("tab", tab, settings.ignore));
});

chrome.windows.onFocusChanged.addListener((windowId) => push(simpleEvent("focus", { window_id: windowId })));

chrome.runtime.onMessage.addListener((msg, sender) => {
  const tab = sender.tab;
  if (!tab || tab.incognito) return;
  if (msg?.t === "media") {
    withCapture((state) => {
      const on = setCapture(state, tab.id, sender.frameId, msg.capturing === true);
      if (on !== null) push(mediaEvent(tab.windowId, tab.id, on));
    });
  } else if (msg?.t === "interaction" && allowInteraction(lastInteraction, tab.id, Date.now())) {
    push(simpleEvent("interaction", { window_id: tab.windowId, tab_id: tab.id }));
  }
});

chrome.tabs.onRemoved.addListener((tabId, { windowId }) => {
  lastInteraction.delete(tabId);
  withCapture((state) => {
    if (dropTab(state, tabId)) push(mediaEvent(windowId, tabId, false));
  });
});

const mediaEvent = (windowId, tabId, capturing) => simpleEvent("media", { window_id: windowId, tab_id: tabId, capturing });

// Capture state lives in session storage so it survives service-worker restarts; updates are serialised.
let captureLock = Promise.resolve();
function withCapture(fn) {
  captureLock = captureLock
    .then(async () => {
      const { capture = {} } = await chrome.storage.session.get("capture");
      await fn(capture);
      await chrome.storage.session.set({ capture });
    })
    .catch(() => {});
  return captureLock;
}

// Snapshot on every service-worker start so the daemon can rebuild browser state.
async function snapshot() {
  await ready;
  const focused = await chrome.windows.getLastFocused().catch(() => null);
  push(simpleEvent("snapshot", { focused_window_id: focused?.focused ? focused.id : -1 }));
  for (const tab of await chrome.tabs.query({ active: true })) push(tabEvent("tab", tab, settings.ignore));
  for (const tab of await chrome.tabs.query({ audible: true })) push(tabEvent("audible", tab, settings.ignore));
  await withCapture(async (state) => {
    for (const id of Object.keys(state)) {
      const tab = await chrome.tabs.get(Number(id)).catch(() => null);
      if (tab) push(mediaEvent(tab.windowId, tab.id, true));
      else delete state[id];
    }
  });
}
snapshot();
