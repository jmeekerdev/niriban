// MAIN world, meeting sites only: reports whether this page holds a live mic/camera track, never what.
(() => {
  const md = navigator.mediaDevices;
  if (!md?.getUserMedia) return;
  const live = new Set();
  let capturing = false;

  const update = () => {
    for (const t of live) if (t.readyState !== "live") live.delete(t);
    if (live.size > 0 === capturing) return;
    capturing = !capturing;
    dispatchEvent(new CustomEvent("niriban:media", { detail: capturing }));
  };
  const watch = (t) => {
    live.add(t);
    t.addEventListener("ended", update);
  };

  const owner = Object.hasOwn(md, "getUserMedia") ? md : Object.getPrototypeOf(md);
  const getUserMedia = owner.getUserMedia;
  owner.getUserMedia = async function (...args) {
    const stream = await getUserMedia.apply(this, args);
    stream.getTracks().forEach(watch);
    update();
    return stream;
  };
  const proto = MediaStreamTrack.prototype;
  const { stop, clone } = proto;
  proto.stop = function () {
    stop.call(this);
    update();
  };
  proto.clone = function () {
    const copy = clone.call(this);
    if (live.has(this)) watch(copy);
    return copy;
  };
  setInterval(update, 5000); // catches tracks ended without an event (device unplugged, permission revoked)
})();
