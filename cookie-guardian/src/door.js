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
