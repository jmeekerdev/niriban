// Reports only that the user interacted with this page (never what), at most once per 20 s.
(() => {
  let last = 0;
  const notify = () => {
    const now = Date.now();
    if (now - last < 20000) return;
    last = now;
    try {
      chrome.runtime.sendMessage({ t: "interaction" });
    } catch {
      /* extension reloaded; this page's script is orphaned */
    }
  };
  for (const type of ["keydown", "mousedown", "wheel", "touchstart"]) {
    addEventListener(type, notify, { capture: true, passive: true });
  }
})();
