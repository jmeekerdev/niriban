import { DEFAULTS, parseIgnore } from "./lib.js";

const $ = (id) => document.getElementById(id);
const status = (msg) => ($("status").textContent = msg);

const s = await chrome.storage.local.get(DEFAULTS);
$("token").value = s.token;
$("port").value = s.port;
$("ignore").value = s.ignore.join("\n");

$("save").onclick = async () => {
  await chrome.storage.local.set({
    token: $("token").value.trim(),
    port: Number($("port").value) || DEFAULTS.port,
    ignore: parseIgnore($("ignore").value),
  });
  status("Saved.");
};

$("test").onclick = async () => {
  try {
    const r = await fetch(`http://127.0.0.1:${Number($("port").value)}/v1/ping`, {
      headers: { Authorization: `Bearer ${$("token").value.trim()}` },
    });
    status(r.status === 204 ? "Connected: daemon accepted the token." : `Daemon answered ${r.status}.`);
  } catch (e) {
    status(`Cannot reach daemon: ${e.message}`);
  }
};
