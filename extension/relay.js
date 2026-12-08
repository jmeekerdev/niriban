// Isolated world, meeting sites only: forwards media.js's capture state to the service worker.
(() => {
  let capturing = false;
  const send = (on) => {
    if (on === capturing) return;
    capturing = on;
    try {
      chrome.runtime.sendMessage({ t: "media", capturing: on });
    } catch {
      /* extension reloaded; this page's script is orphaned */
    }
  };
  addEventListener("niriban:media", (e) => send(e.detail === true));
  addEventListener("pagehide", () => send(false));
})();
