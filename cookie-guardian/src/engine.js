"use strict";
// The rules of Cookie Guardian. No browser calls in this file, so every rule
// can be tested without a browser. Same input, same answer.
//
// Cookie values are looked at in memory for one thing only (does it look
// like an ID?). They are never returned, stored, logged or sent anywhere.
const Engine = (() => {
  const DB = typeof module !== "undefined" ? require("./known.js") : OCD;
  // Well-known cookies. "track" = removed even on sites the user keeps.
  // Facts collected by hand from the vendors' public descriptions.
  const KNOWN = [
    [/^_ga(_[A-Z0-9]+)?$/, "analytics", "Google Analytics", true],
    [/^_gid$/, "analytics", "Google Analytics", true],
    [/^_gat(_.+)?$/, "analytics", "Google Analytics", true],
    [/^__utm[abcvz]$/, "analytics", "Google Analytics", true],
    [/^_gcl_(au|aw|dc|gb)$/, "advertising", "Google Ads", true],
    [/^__gads$|^__gpi$/, "advertising", "Google Ads", true],
    [/^_fb[pc]$/, "advertising", "Meta (Facebook)", true],
    [/^_uet[sv]id$/, "advertising", "Microsoft Ads", true],
    [/^_clck$|^_clsk$/, "analytics", "Microsoft Clarity", true],
    [/^_ttp$/, "advertising", "TikTok", true],
    [/^_pin_unauth$/, "advertising", "Pinterest", true],
    [/^_scid(_r)?$/, "advertising", "Snapchat", true],
    [/^_hj(Session|SessionUser|id|FirstSeen).*/, "analytics", "Hotjar", true],
    [/^ajs_anonymous_id$/, "analytics", "Segment", true],
    [/^amplitude_id.*|^AMP_[0-9a-f]{6,}$/, "analytics", "Amplitude", true],
    [/^mp_[0-9a-f]{32}_mixpanel$/, "analytics", "Mixpanel", true],
    [/^_pk_(id|ses)\..+/, "analytics", "Matomo", true],
    [/^__hstc$|^hubspotutk$/, "analytics", "HubSpot", true],
    [/^cto_bundle$/, "advertising", "Criteo", true],
    [/^__cf_bm$|^cf_clearance$/, "security", "Cloudflare", false],
    [/^OptanonConsent$|^OptanonAlertBoxClosed$/, "preference", "OneTrust", false],
    [/^CookieConsent$/, "preference", "Cookiebot", false],
    [/^euconsent-v2$/, "preference", "IAB", false]
  ];

  // Domains whose business is ads or tracking.
  const TRACKERS = [
    "doubleclick.net", "googleadservices.com", "adnxs.com", "criteo.com", "criteo.net",
    "rubiconproject.com", "pubmatic.com", "openx.net", "casalemedia.com", "taboola.com",
    "outbrain.com", "scorecardresearch.com", "quantserve.com", "demdex.net", "adsrvr.org",
    "bidswitch.net", "smartadserver.com", "adform.net", "mathtag.com", "rlcdn.com",
    "bluekai.com", "crwdcntrl.net", "agkn.com", "tapad.com", "id5-sync.com", "hotjar.com",
    "clarity.ms", "moatads.com", "3lift.com", "sharethrough.com"
  ];

  // Where statistics scripts call home. Only used by the no box.
  const PHONES = ["google-analytics.com", "analytics.google.com", "mixpanel.com", "amplitude.com", "braze.com", "braze.eu",
    "segment.io", "segment.com", "fullstory.com", "mouseflow.com", "chartbeat.net", "bat.bing.com"];

  const LOGIN = /(^|[-_.])(sess(ion)?(id)?|sid|auth|login|logged_?in|user_?session|remember(_?me)?|account|jwt|sso|phpsessid|jsessionid|connect\.sid)([-_.]|$)|^(phpsessid|jsessionid|asp\.net_sessionid|sessionid|__secure-.*sid.*|sidcc)$/i;
  // Logins at Google and Facebook. The database calls these marketing.
  const ACCOUNT = /^(c_user|m_user|xs|SID|HSID|SSID|APISID|SAPISID|SIDCC|OSID|LSID|COMPASS|LOGIN_INFO|__Secure-(OSID|\dP(SID|APISID|SIDCC|SIDTS)))$/;
  // Many sites give every visitor a "session", so that alone is no hint.
  const HINT = /auth|log_?(ged_?)?in|user_?session|remember|account|jwt|sso/i;
  // Everyone meets these three, so their names say nothing about you.
  const EVERYWHERE = /^(Google|Facebook|DoubleClick\/Google Marketing|Bing \/ Microsoft|Microsoft)$/;
  const SECURITY = /csrf|xsrf|__requestverificationtoken/i;
  // Keeping the left site logged in usually needs the right one too.
  const NEEDS = {
    "youtube.com": "google.com", "gmail.com": "google.com", "instagram.com": "facebook.com",
    "messenger.com": "facebook.com", "outlook.com": "live.com", "office.com": "live.com"
  };
  const MONTH = 30.44 * 86400;

  const bare = d => String(d || "").replace(/^\./, "").toLowerCase();
  const site = host => bare(host).replace(/^www\./, "");
  const under = (d, s) => d === s || d.endsWith("." + s);

  // A cookie belongs to a kept site if either name contains the other. A
  // cookie set for a parent domain is really sent to the kept site, and
  // browsers refuse cookies for whole suffixes such as ".co.uk".
  const belongs = (domain, kept) => {
    const d = site(domain), k = site(kept);
    return under(d, k) || (under(k, d) && d.includes("."));
  };

  const topSite = c => {
    const t = c.partitionKey && c.partitionKey.topLevelSite;
    if (t) { try { return site(new URL(t).hostname); } catch { return ""; } }
    return c.firstPartyDomain ? site(c.firstPartyDomain) : "";
  };

  const looksLikeId = v => {
    if (typeof v !== "string" || v.length < 16 || v.length > 512) return false;
    const run = (v.match(/[A-Za-z0-9_-]{16,}/) || [""])[0];
    return /\d/.test(run) && /[A-Za-z]/.test(run) && new Set(run).size >= 9;
  };

  // label is the name without the part that differs from site to site. That
  // part is often the site's customer number at the tracker, so it would tell
  // where the cookie came from.
  const LABELS = ["_ga_", "_gat_", "_hjSessionUser_", "_hjSession_", "_hjid_", "_hjFirstSeen", "AMP_", "amplitude_id", "mp_", "_pk_id.", "_pk_ses."];
  function label(name, prefix) {
    const p = LABELS.find(x => name.startsWith(x) && name.length > x.length) || prefix;
    if (p) return p + "…";
    return /\d{5}|[0-9a-f]{8}/i.test(name) ? "" : name;
  }

  // lookUp finds a cookie in the Open Cookie Database.
  function lookUp(name, d) {
    const hits = DB.filter(x => (x[4] ? name.startsWith(x[0]) : name === x[0]) && (!x[1] || under(d, x[1])));
    return hits.find(x => x[1]) || hits[0];
  }

  // track = goes even from kept sites. Only our own short, checked list and
  // tracker domains give that; the database never does.
  // stone = may be named in the graveyard without telling where you were.
  // classify → { cls, confidence, owner, track, why: [codes] }
  function classify(c, now) {
    const d = site(c.domain);
    const known = KNOWN.find(k => k[0].test(c.name));
    if (known) return { cls: known[1], confidence: "high", owner: known[2], track: known[3], why: ["known"], stone: known[1] === "analytics" || known[1] === "advertising", label: label(c.name) };

    const top = topSite(c);
    const third = !!top && !belongs(d, top);
    const tracker = TRACKERS.find(t => under(d, t));
    const long = !c.session && c.expirationDate && c.expirationDate - now > 13 * MONTH;
    const id = looksLikeId(c.value);

    // Security guard: never call these tracking because of signals alone.
    if (!tracker) {
      if (SECURITY.test(c.name)) return { cls: "security", confidence: "low", owner: "", track: false, why: ["csrf"] };
      if (ACCOUNT.test(c.name) || LOGIN.test(c.name)) return { cls: "login", confidence: "low", owner: "", track: false, why: ["loginName"], hint: ACCOUNT.test(c.name) || (HINT.test(c.name) && !/^(no|false|0)?$/i.test(c.value || "")) };
      if (/^__(Host|Secure)-/.test(c.name)) return { cls: "security", confidence: "low", owner: "", track: false, why: ["prefix"] };
    }
    const why = [];
    const db = !tracker && lookUp(c.name, d);
    if (db) return { cls: db[3] === "A" ? "analytics" : "advertising", confidence: "medium", owner: db[2], track: false,
      why: ["db"], stone: !db[1] || third || EVERYWHERE.test(db[2]), label: label(c.name, db[4] ? db[0] : "") };
    if (tracker) why.push("trackerDomain");
    if (third) why.push("thirdParty");
    if (long) why.push("long");
    if (id && (third || tracker)) why.push("id"); // random-looking alone means nothing
    if (tracker) return { cls: "tracking", confidence: why.length > 1 ? "medium" : "low", owner: tracker, track: true, why, stone: true };
    if (third && long && id) return { cls: "suspicious", confidence: "low", owner: "", track: false, why };
    return { cls: "unknown", confidence: "none", owner: "", track: false, why };
  }

  // keptBy → the kept site this cookie belongs to, or "".
  function keptBy(c, kept) {
    const top = topSite(c);
    for (const k of kept) {
      if (belongs(c.domain, k)) return k;
      if (top && belongs(top, k)) return k; // e.g. a payment window inside a kept site
    }
    return "";
  }

  // plan sorts every cookie into groups by site and decides stay or go.
  function plan(cookies, kept, now) {
    const groups = new Map();
    let stay = 0, go = 0, trackers = 0;
    for (const c of cookies) {
      const info = classify(c, now);
      const k = keptBy(c, kept);
      const remove = !k || info.track;
      const name = k || topSite(c) || site(c.domain);
      let g = groups.get(name);
      if (!g) groups.set(name, g = { site: name, kept: !!k, stay: 0, go: 0, login: false, trackers: 0, items: [] });
      g.items.push({ cookie: c, info, remove });
      if (remove) { g.go++; go++; } else { g.stay++; stay++; }
      if (info.track) { g.trackers++; trackers++; }
      if (info.hint) g.login = true;
    }
    const list = [...groups.values()].sort((a, b) =>
      b.kept - a.kept || b.login - a.login || b.items.length - a.items.length || a.site.localeCompare(b.site));
    return { groups: list, stay, go, trackers };
  }

  const hostOf = u => { try { return new URL(u).hostname; } catch { return ""; } };

  // drawers → the hosts whose own storage (localStorage and so on) may be
  // emptied. seen = [host, site in the address bar] pairs. A host used inside
  // a ticked site is left alone, since Firefox would empty it there too.
  function drawers(seen, kept) {
    const out = new Map();
    for (const [host, top] of seen) {
      const h = bare(host);
      if (!/^[a-z0-9.-]+$/.test(h)) continue;
      const tracker = [...TRACKERS, ...PHONES].some(x => under(site(h), x));
      const spare = kept.some(k => belongs(h, k) || (!tracker && !!top && belongs(top, k)));
      out.set(h, (out.has(h) ? out.get(h) : true) && !spare);
    }
    return [...out].filter(x => x[1]).map(x => x[0]).sort();
  }

  // phone → true if this is a known tracker called from another site.
  function phone(url, top) {
    const h = site(hostOf(url)), t = site(hostOf(top));
    return !!h && !(t && belongs(h, t)) && [...TRACKERS, ...PHONES].some(x => under(h, x));
  }

  // pocket → what may be left of a Cookie header. The site in the address bar
  // decides: no tick, nothing. With a tick, everything but known trackers.
  function pocket(header, url, top, kept) {
    const h = site(hostOf(url)), t = site(hostOf(top));
    if (!h || !t || !kept.some(k => belongs(t, k))) return "";
    return header.split(/;\s*/).filter(p => {
      const i = p.indexOf("=");
      return !classify({ name: i < 0 ? "" : p.slice(0, i), value: p.slice(i + 1), domain: h, session: true }, 0).track;
    }).join("; ");
  }

  const missing = kept => kept.filter(k => NEEDS[k] && !kept.some(x => belongs(NEEDS[k], x)))
    .map(k => ({ site: k, needs: NEEDS[k] }));

  // lifeLeft → [number, unit] or null for a session cookie.
  function lifeLeft(c, now) {
    if (c.session || !c.expirationDate) return null;
    const s = Math.max(0, c.expirationDate - now);
    if (s >= 360 * 86400) return [Math.round(s / (365.25 * 86400)), "year"];
    if (s >= 45 * 86400) return [Math.round(s / MONTH), "month"];
    if (s >= 86400) return [Math.round(s / 86400), "day"];
    if (s >= 3600) return [Math.round(s / 3600), "hour"];
    return [Math.max(1, Math.round(s / 60)), "minute"];
  }

  // key identifies a cookie without its value.
  const key = c => JSON.stringify([c.storeId, c.domain, c.path, c.name, c.firstPartyDomain || "",
    (c.partitionKey && c.partitionKey.topLevelSite) || ""]);

  // removal arguments for cookies.remove()
  function removal(c) {
    const h = bare(c.domain);
    const r = { url: (c.secure ? "https://" : "http://") + (h.includes(":") && !h.startsWith("[") ? `[${h}]` : h) + c.path,
      name: c.name, storeId: c.storeId, firstPartyDomain: c.firstPartyDomain || "" };
    if (c.partitionKey) r.partitionKey = c.partitionKey;
    return r;
  }

  return { classify, plan, keptBy, belongs, site, topSite, missing, lifeLeft, key, removal, looksLikeId, lookUp, label, phone, pocket, drawers, hostOf };
})();
if (typeof module !== "undefined") module.exports = Engine;
