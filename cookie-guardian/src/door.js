"use strict";
// The no box. When it is on, cookies may come in but are not sent back,
// except to ticked sites. Off until the user turns it on. Counts are kept in
// memory only, and never which sites they were about.
let on = false, kept = [], noes = 0, cuts = 0;
const read = async () => { const s = await browser.storage.local.get(["door", "kept"]); on = s.door === true; kept = s.kept || []; };
let ready = read();
// Where there may be a drawer to empty. In memory only: on disk it would be a
// diary. An extension cannot ask Firefox which sites have stored something.
const seen = new Map();
browser.storage.onChanged.addListener(() => { ready = read(); });

const topOf = r => {
  if (r.type === "main_frame") return r.url;
  const a = r.frameAncestors || [];
  return a.length ? a[a.length - 1].url : r.documentUrl || r.originUrl || r.url;
};
const ALL = { urls: ["<all_urls>"] };

// Cut the phone line: known trackers called from another site.
browser.webRequest.onBeforeRequest.addListener(async r => {
  if (!r.incognito) {
    const pair = [Engine.hostOf(r.url), Engine.hostOf(topOf(r))];
    if (pair[0]) seen.set(pair.join(" "), pair);
  }
  await ready;
  if (!on || r.type === "main_frame" || !Engine.phone(r.url, topOf(r))) return {};
  cuts++;
  return { cancel: true };
}, ALL, ["blocking"]);

// Empty the pockets: what the Cookie header may still say.
browser.webRequest.onBeforeSendHeaders.addListener(async r => {
  await ready;
  if (!on) return {};
  let changed = false;
  const requestHeaders = [];
  for (const h of r.requestHeaders) {
    if (h.name.toLowerCase() !== "cookie") { requestHeaders.push(h); continue; }
    const value = Engine.pocket(h.value || "", r.url, topOf(r), kept);
    if (value === h.value) { requestHeaders.push(h); continue; }
    changed = true;
    if (value) requestHeaders.push({ name: h.name, value });
  }
  if (!changed) return {};
  noes++;
  return { requestHeaders };
}, ALL, ["blocking", "requestHeaders"]);

browser.runtime.onMessage.addListener(m => {
  if (m === "count") return Promise.resolve({ noes, cuts });
  if (m === "seen") return Promise.resolve([...seen.values()]);
  if (m === "emptied") { seen.clear(); return Promise.resolve(); }
});

// CluckingPrints: really makes the window an ordinary size, and back again.
// The old size is kept in memory only.
const before = new Map();
async function resize(size) {
  const w = await browser.windows.getLastFocused({ windowTypes: ["normal"] });
  if (size === "back") {
    const o = before.get(w.id); if (!o) return false;
    before.delete(w.id);
    if (o.state !== "normal") await browser.windows.update(w.id, { state: o.state });
    else await browser.windows.update(w.id, { left: o.left, top: o.top, width: o.width, height: o.height });
    return true;
  }
  const want = Object.hasOwn(Prints.SIZES, size) && Prints.SIZES[size]; if (!want) return false;
  if (!before.has(w.id)) before.set(w.id, { state: w.state, left: w.left, top: w.top, width: w.width, height: w.height });
  if (w.state !== "normal") { await browser.windows.update(w.id, { state: "normal" }); await new Promise(r => setTimeout(r, 300)); }
  // The page should get the ordinary width, so add borders and any sidebar.
  const now = await browser.windows.get(w.id), [tab] = await browser.tabs.query({ active: true, windowId: w.id });
  const extra = Math.min(Math.max(now.width - ((tab && tab.width) || now.width), 0), 500);
  await browser.windows.update(w.id, { width: want[0] + extra, height: want[1] });
  return true;
}
browser.windows.onRemoved.addListener(id => before.delete(id));
browser.runtime.onMessage.addListener(m => {
  if (m === "resized") return browser.windows.getLastFocused({ windowTypes: ["normal"] }).then(w => before.has(w.id));
  if (m && typeof m === "object" && typeof m.size === "string") return resize(m.size);
});
