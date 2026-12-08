// Pure helpers shared by the service worker and options page; unit-tested with `node --test`.

export const DEFAULTS = { port: 47321, token: "", ignore: [] };
export const FLUSH_MS = 2000;
export const MAX_QUEUE = 500;
export const INTERACTION_THROTTLE_MS = 20000;

// Keeps only scheme, host and path; credentials, query and fragment never leave the browser.
export function stripURL(raw) {
  try {
    const u = new URL(raw);
    if (u.protocol !== "http:" && u.protocol !== "https:") return u.protocol;
    return u.origin + u.pathname;
  } catch {
    return "";
  }
}

// True when the URL's host equals or is a subdomain of an ignored domain.
export function isIgnored(raw, ignore) {
  let host;
  try {
    host = new URL(raw).hostname;
  } catch {
    return false;
  }
  return ignore.some((d) => host === d || host.endsWith("." + d));
}

// Parses the options textarea: one domain per line, comments with #.
export function parseIgnore(text) {
  return text
    .split("\n")
    .map((l) => l.replace(/#.*/, "").trim().toLowerCase())
    .filter(Boolean);
}

// Builds a tab/audible event, or null when the tab must not be reported.
export function tabEvent(kind, tab, ignore) {
  if (!tab || tab.incognito || !tab.url || isIgnored(tab.url, ignore)) return null;
  return {
    ts_ms: Date.now(),
    source: "browser",
    kind,
    data: {
      window_id: tab.windowId,
      tab_id: tab.id,
      url: stripURL(tab.url),
      title: tab.title || "",
      audible: !!tab.audible,
    },
  };
}

export function simpleEvent(kind, data) {
  return { ts_ms: Date.now(), source: "browser", kind, data };
}

// Appends to a bounded queue, dropping the oldest entries.
export function enqueue(queue, ev) {
  if (!ev) return queue;
  queue.push(ev);
  if (queue.length > MAX_QUEUE) queue.splice(0, queue.length - MAX_QUEUE);
  return queue;
}

// Returns true if this tab may report interaction now, recording the time.
export function allowInteraction(last, tabId, now) {
  if (now - (last.get(tabId) ?? -Infinity) < INTERACTION_THROTTLE_MS) return false;
  last.set(tabId, now);
  return true;
}

// Records one frame's capture state in {tabId: [frameIds]}; returns the tab's new state when it flips, else null.
export function setCapture(state, tabId, frameId, on) {
  const frames = new Set(state[tabId] ?? []);
  const was = frames.size > 0;
  if (on) frames.add(frameId);
  else frames.delete(frameId);
  if (frames.size) state[tabId] = [...frames];
  else delete state[tabId];
  return frames.size > 0 === was ? null : !was;
}

// Forgets a tab; returns true if it was capturing.
export function dropTab(state, tabId) {
  const was = tabId in state;
  delete state[tabId];
  return was;
}
