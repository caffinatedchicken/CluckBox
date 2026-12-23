"use strict";
// The window. Everything from a website (names, domains) is shown as plain
// text; nothing is ever inserted as HTML.
const $ = id => document.getElementById(id);
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; };
const many = (key, n) => say(T[n === 1 ? key + "1" : key], { n });
const now = () => Date.now() / 1000;
const MAX_STONES = 60;
let kept = [], here = "", open = new Set();

async function allCookies() {
  // Every container that exists, not only those with open tabs. Private
  // windows are left alone.
  const stores = new Set(["firefox-default"]);
  for (const s of await browser.cookies.getAllCookieStores()) stores.add(s.id);
  const out = new Map();
  for (const storeId of stores) {
    if (storeId.startsWith("firefox-private")) continue;
    // partitionKey {} = also the separated third-party cookies.
    for (const c of await browser.cookies.getAll({ storeId, firstPartyDomain: null, partitionKey: {} })) out.set(Engine.key(c), c);
  }
  return [...out.values()];
}

const time = l => `${l[0]} ${T[l[1]][l[0] === 1 ? 0 : 1]}`;
const ends = l => l ? say(T.ends, { t: time(l) }) : T.session;

function explain(info) {
  const w = info.why.map(k => say(T.why[k], { o: info.owner }));
  return (w.length ? w : [T.why.none]).join(" ");
}

function drawSite(g) {
  const box = el("div", "site"), row = el("div", "row");
  const tick = el("input"); tick.type = "checkbox"; tick.checked = g.kept; tick.dataset.site = g.site;
  tick.setAttribute("aria-label", say(T.keepAria, { s: g.site }));
  tick.onchange = () => guard(() => setKept(g.site, tick.checked));
  const head = el("button"); head.setAttribute("aria-expanded", open.has(g.site));
  const name = el("span", "name", g.site); if (g.login && !g.kept) name.append(el("span", "tag", T.loginHint));
  const num = el("span", "num");
  if (g.stay) num.append(el("span", "stay", `${g.stay} ${T.stays}`));
  if (g.stay && g.go) num.append(" · ");
  if (g.go) num.append(el("span", "go", `${g.go} ${T.goes}`));
  head.append(name, num);
  row.append(tick, head); box.append(row);
  const list = el("ul", "items"); list.hidden = !open.has(g.site);
  const fill = () => {
    for (const { cookie: c, info, remove } of g.items) {
      const li = el("li"); li.append(el("b", "", c.name || "(–)"), el("span", "tag", T.cls[info.cls]), el("p", "", `${explain(info)} ${ends(Engine.lifeLeft(c, now()))} `));
      li.lastChild.append(el("span", remove ? "go" : "stay", remove ? T.goes : T.stays)); list.append(li);
    }
  };
  if (!list.hidden) fill();
  head.onclick = () => {
    list.hidden = !list.hidden; head.setAttribute("aria-expanded", !list.hidden);
    if (list.hidden) open.delete(g.site); else { open.add(g.site); if (!list.childNodes.length) fill(); }
  };
  box.append(list);
  return box;
}

const drawers = async () => Engine.drawers(await browser.runtime.sendMessage("seen") || [], kept);

// Empties localStorage, sessionStorage, IndexedDB and service workers on every
// address we know of outside the ticked sites. Firefox does not say whether
// there was anything in them, so this returns only whether it was asked.
async function emptyDrawers(cookies) {
  const seen = await browser.runtime.sendMessage("seen") || [];
  for (const c of cookies) for (const h of [c.domain, "www." + Engine.site(c.domain)]) seen.push([h, Engine.topSite(c)]);
  for (const t of await browser.tabs.query({})) if (!t.incognito && t.url) seen.push([Engine.hostOf(t.url), ""]);
  const hostnames = Engine.drawers(seen, kept);
  if (hostnames.length) await browser.browsingData.remove({ hostnames }, { localStorage: true, indexedDB: true, serviceWorkers: true });
  await browser.runtime.sendMessage("emptied");
  return hostnames.length > 0;
}

async function draw() {
  const p = Engine.plan(await allCookies(), kept, now());
  const full = (await drawers()).length > 0;
  $("count").textContent = many("count", p.stay + p.go);
  $("here").className = here ? "" : "off";
  $("hereBox").checked = !!here && kept.some(k => Engine.belongs(here, k));
  $("hereText").textContent = here ? say(T.thisSite, { s: here }) : T.thisSiteOff;
  $("list").replaceChildren(...(p.groups.length ? p.groups.map(drawSite) : [el("p", "muted", T.empty)]));
  $("hints").replaceChildren(...Engine.missing(kept).map(m => el("p", "note", say(T.needs, { a: m.site, b: m.needs }))));
  $("bury").textContent = p.go ? many("bury", p.go) : full ? T.buryDrawers : T.nothing;
  $("bury").disabled = !p.go && !full;
  return p;
}

async function drawDoor() {
  const { door = false } = await browser.storage.local.get("door");
  const { noes = 0, cuts = 0 } = await browser.runtime.sendMessage("count") || {};
  $("doorBox").checked = door === true;
  $("doorText").textContent = door ? say(T.doorOn, { n: noes, c: cuts }) : T.doorOff;
}
async function setDoor(x) {
  await browser.storage.local.set({ door: x });
  await drawDoor();
  $("message").textContent = x ? T.doorHint : "";
}

async function setKept(s, on) {
  s = Engine.site(s);
  kept = kept.filter(k => k !== s && !(!on && Engine.belongs(s, k)));
  if (on) kept.push(s);
  kept.sort();
  await browser.storage.local.set({ kept });
  await draw();
}

async function bury() {
  const before = await allCookies(), p = Engine.plan(before, kept, now());
  const gone = p.groups.flatMap(g => g.items).filter(i => i.remove);
  for (const i of gone) { try { await browser.cookies.remove(Engine.removal(i.cookie)); } catch { /* counted below */ } }
  const asked = await emptyDrawers(before);
  // What counts is what is left, not what remove() said.
  const left = new Set((await allCookies()).map(Engine.key));
  const dead = gone.filter(i => !left.has(Engine.key(i.cookie)));
  await digGraves(dead);
  const msg = [many("done", dead.length)];
  if (dead.length < gone.length) msg.push(say(T.left, { n: gone.length - dead.length }), T.back);
  if (asked) msg.push(T.drawers);
  $("message").textContent = msg.join(" ");
  await draw();
}

// Only known trackers get a headstone of their own, with name and owner. Which
// site they were found on would be a diary of what the user visits. The rest
// share the grave of the unknown cookie: a number, nothing else.
async function digGraves(dead) {
  let { graves = [], total = 0, unknown = 0 } = await browser.storage.local.get(["graves", "total", "unknown"]);
  for (const { cookie: c, info } of dead) {
    if (!info.stone) { if (info.cls === "unknown" || info.cls === "suspicious") unknown++; continue; }
    const name = (info.label || "–").slice(0, 40), life = Engine.lifeLeft(c, now());
    let g = graves.find(x => x.name === name && x.owner === info.owner);
    if (!g) graves.push(g = { name, owner: info.owner, n: 0, life });
    g.n++; g.life = life;
  }
  graves.sort((a, b) => b.n - a.n);
  await browser.storage.local.set({ graves: graves.slice(0, MAX_STONES), total: total + dead.length, unknown });
}

async function drawGraves() {
  const { graves = [], total = 0, unknown = 0 } = await browser.storage.local.get(["graves", "total", "unknown"]);
  const out = [];
  if (total) out.push(el("p", "", many("total", total)));
  if (!total) out.push(el("p", "muted", T.graveEmpty));
  else {
    const yard = el("div", "yard");
    for (const g of graves) {
      const s = el("div", "stone", "R.I.P.");
      s.append(el("b", "", g.name === "–" ? g.owner : g.name));
      if (g.name !== "–") s.append(el("div", "", g.owner));
      s.append(el("div", "", g.life ? say(T.lived, { t: time(g.life) }) : T.livedS));
      if (g.n > 1) s.append(el("div", "", say(T.times, { n: g.n })));
      yard.append(s);
    }
    if (unknown) {
      const s = el("div", "stone unknown", "R.I.P.");
      s.append(el("b", "", T.unknownStone), el("div", "", say(T.unknownN, { n: unknown })));
      yard.append(s);
    }
    const rest = total - unknown - graves.reduce((n, g) => n + g.n, 0);
    out.push(yard, ...(rest > 0 ? [el("p", "muted", say(T.rest, { n: rest }))] : []), el("p", "muted", T.graveIntro));
  }
  if (total) {
    const b = el("button", "", T.clear); b.id = "clear";
    b.onclick = () => guard(async () => { await browser.storage.local.remove(["graves", "total", "unknown"]); await drawGraves(); });
    out.push(b);
  }
  $("grave").replaceChildren(...out);
}

function show(tab) {
  for (const [t, s] of [["tabNow", "now"], ["tabGrave", "grave"], ["tabPrints", "prints"]]) { $(t).setAttribute("aria-selected", t === tab); $(s).hidden = t !== tab; }
  document.body.classList.toggle("onPrints", tab === "tabPrints");
  if (tab === "tabGrave") guard(drawGraves);
  if (tab === "tabPrints") { asking(false); $("message").textContent = ""; guard(drawPrints); }
}
const asking = on => { $("ask").hidden = !on; $("bury").hidden = on; if (on) $("yes").focus(); };
async function guard(f) { try { await f(); } catch (e) { $("message").textContent = say(T.error, { e: e.message }); } }

guard(async () => {
  document.documentElement.lang = LANG;
  $("tabNow").textContent = T.tabNow; $("tabGrave").textContent = T.tabGrave; $("tabPrints").textContent = "CluckingPrints";
  $("sure").textContent = T.sure; $("yes").textContent = T.yes; $("no").textContent = T.no; $("limits").textContent = T.limits;
  $("tabNow").onclick = () => show("tabNow"); $("tabGrave").onclick = () => show("tabGrave"); $("tabPrints").onclick = () => show("tabPrints");
  $("bury").onclick = () => { $("message").textContent = ""; asking(true); };
  $("no").onclick = () => asking(false);
  $("yes").onclick = () => { asking(false); $("bury").disabled = true; guard(bury); };
  $("hereBox").onchange = () => guard(() => setKept(here, $("hereBox").checked));
  $("doorName").textContent = T.door; $("doorBox").onchange = () => guard(() => setDoor($("doorBox").checked));
  ({ kept = [] } = await browser.storage.local.get("kept"));
  const [tab] = await browser.tabs.query({ active: true, currentWindow: true });
  try { const u = new URL(tab.url); if (/^https?:$/.test(u.protocol)) here = Engine.site(u.hostname); } catch { /* no website */ }
  await draw();
  await drawDoor();
});
