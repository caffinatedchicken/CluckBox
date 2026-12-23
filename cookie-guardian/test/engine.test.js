"use strict";
const test = require("node:test"), assert = require("node:assert");
const E = require("../src/engine.js");
const NOW = 1_800_000_000, YEAR = 365.25 * 86400;
const ck = (name, domain, o = {}) => ({ name, domain, path: "/", value: "x", session: true, storeId: "firefox-default", ...o });
const ID = "a8F3kQ9zLmX2vB7nR5tY";

test("known trackers are recognised", () => {
  for (const n of ["_ga", "_ga_AB12CD34", "_gid", "_fbp", "_hjSessionUser_123", "_uetsid"]) {
    const r = E.classify(ck(n, "shop.example"), NOW);
    assert.equal(r.track, true, n); assert.equal(r.confidence, "high", n);
  }
});
test("login and CSRF cookies are never called tracking, however random", () => {
  for (const n of ["sessionid", "PHPSESSID", "csrftoken", "XSRF-TOKEN", "user_session", "__Host-id", "connect.sid", "auth_token", "remember_me", "JSESSIONID"]) {
    const r = E.classify(ck(n, ".pay.example", { value: ID, session: false, expirationDate: NOW + 5 * YEAR, partitionKey: { topLevelSite: "https://shop.example" } }), NOW);
    assert.equal(r.track, false, n); assert.ok(["login", "security"].includes(r.cls), n + " " + r.cls);
  }
});
test("random-looking alone is not suspicious", () => {
  const r = E.classify(ck("k", "site.example", { value: ID, session: false, expirationDate: NOW + 5 * YEAR }), NOW);
  assert.equal(r.cls, "unknown"); assert.ok(!r.why.includes("id"));
});
test("no login name saves a cookie on a tracker's own domain", () => {
  assert.equal(E.classify(ck("sid", ".doubleclick.net"), NOW).track, true);
});
test("look-alike domains do not count", () => {
  assert.equal(E.classify(ck("a", "notdoubleclick.net"), NOW).track, false);
  assert.equal(E.belongs("evilgithub.com", "github.com"), false);
  assert.equal(E.belongs("github.com.evil.example", "github.com"), false);
  assert.equal(E.belongs("com", "github.com"), false);
});
test("everything goes except ticked sites, and trackers go there too", () => {
  const p = E.plan([ck("user_session", "github.com"), ck("x", ".github.com"), ck("y", "gist.github.com"), ck("_ga", ".github.com"),
    ck("sessionid", "shop.example"), ck("IDE", ".doubleclick.net")], ["github.com"], NOW);
  assert.equal(p.stay, 3); assert.equal(p.go, 3); assert.equal(p.groups[0].site, "github.com");
});
test("nothing ticked: nothing stays", () => assert.equal(E.plan([ck("a", "a.example")], [], NOW).stay, 0));
test("a payment frame inside a kept site stays, a tracker inside it goes", () => {
  const pk = { topLevelSite: "https://shop.example" };
  const p = E.plan([ck("cart", "pay.example", { partitionKey: pk }), ck("t", "criteo.com", { partitionKey: pk })], ["shop.example"], NOW);
  assert.deepEqual([p.stay, p.go], [1, 1]);
});
test("tells about sites that belong together", () => {
  assert.deepEqual(E.missing(["youtube.com"]), [{ site: "youtube.com", needs: "google.com" }]);
  assert.deepEqual(E.missing(["youtube.com", "google.com"]), []);
});
test("life left", () => {
  assert.deepEqual(E.lifeLeft(ck("a", "a", { session: false, expirationDate: NOW + 2 * YEAR }), NOW), [2, "year"]);
  assert.equal(E.lifeLeft(ck("a", "a"), NOW), null);
});
test("no cookie value in the key, the verdict or the removal", () => {
  const c = ck("a", ".a.example", { value: "PLANTED-SECRET-VALUE-123456789" });
  assert.ok(!JSON.stringify([E.key(c), E.classify(c, NOW), E.removal(c)]).includes("PLANTED"));
});
test("same input, same answer", () => {
  const c = ck("z", ".criteo.com", { value: ID }), first = JSON.stringify(E.classify(c, NOW));
  for (let i = 0; i < 1000; i++) assert.equal(JSON.stringify(E.classify(c, NOW)), first);
});
test("the big ones' own cookies get a headstone, but stay on ticked sites", () => {
  for (const [n, d] of [["NID", ".google.com"], ["datr", ".facebook.com"], ["fr", ".facebook.com"]]) {
    const r = E.classify(ck(n, d), NOW);
    assert.equal(r.stone, true, n); assert.equal(r.track, false, n);
    assert.equal(E.plan([ck(n, d)], [d.slice(1)], NOW).stay, 1, n);
  }
});
test("logins the database calls marketing are still logins", () => {
  for (const [n, d] of [["c_user", ".facebook.com"], ["xs", ".facebook.com"], ["SID", ".google.com"], ["HSID", ".google.com"], ["__Secure-1PSID", ".google.com"], ["__Secure-3PAPISID", ".google.com"]]) {
    const r = E.classify(ck(n, d), NOW);
    assert.equal(r.cls, "login", n); assert.equal(r.hint, true, n); assert.ok(!r.stone, n);
  }
});
test("a plain session is not shown as a login", () => {
  const p = E.plan([ck("PHPSESSID", "a.example"), ck("auth_token", "b.example")], [], NOW);
  assert.deepEqual(p.groups.map(g => [g.site, g.login]), [["b.example", true], ["a.example", false]]);
});
test("a site's own cookie gets no named stone, that would tell where you were", () => {
  const [n, d] = ["_octo", ".github.com"], r = E.classify(ck(n, d), NOW);
  assert.equal(r.why[0], "db"); assert.ok(!r.stone);
});
test("the database needs the right domain for short names", () => {
  assert.equal(E.classify(ck("fr", "france.example"), NOW).cls, "unknown");
  assert.equal(E.classify(ck("NID", "notgoogle.com"), NOW).cls, "unknown");
});
test("the headstone never carries a site's customer number", () => {
  for (const [n, want] of [["ab.storage.deviceId.4bf3e35a-5be4-4354-8aaa-000000000000", /^ab\.storage\.deviceId/], ["AMP_0269e3a80a", /^AMP_…$/],
    ["mp_d7e83c929082d17b884d6c71de740244_mixpanel", /^mp_…$/], ["_ga_AB12CD34", /^_ga_…$/], ["_gat_UA-1234567-1", /^_gat_…$/], ["_pk_id.7.1fff", /^_pk_id\.…$/], ["_hjSessionUser_1234567", /^_hjSessionUser_…$/], ["_ga", /^_ga$/], ["_fbp", /^_fbp$/]]) {
    const r = E.classify(ck(n, "shop.example"), NOW);
    assert.equal(r.stone, true, n); assert.match(r.label, want, n); assert.doesNotMatch(r.label, /\d{4}|4bf3/);
  }
});
test("security and consent cookies are not trackers and get no headstone", () => {
  for (const n of ["__cf_bm", "cf_clearance", "OptanonConsent"]) assert.ok(!E.classify(ck(n, "a.example"), NOW).stone, n);
});
test("logged_in=no is not a login hint", () => {
  assert.ok(!E.classify(ck("logged_in", ".github.com", { value: "no" }), NOW).hint);
  assert.ok(E.classify(ck("logged_in", ".github.com", { value: "yes" }), NOW).hint);
});
test("no box: no tick, empty pockets; tick, all but trackers", () => {
  const p = (h, u, t, k) => E.pocket(h, u, t, k), c = "user_session=a=b; _ga=1; theme=dark";
  assert.equal(p(c, "https://shop.example/", "https://shop.example/", []), "");
  assert.equal(p(c, "https://www.shop.example/x", "https://shop.example/", ["shop.example"]), "user_session=a=b; theme=dark");
  assert.equal(p("c_user=1", "https://facebook.com/like", "https://news.example/", ["facebook.com"]), "", "a ticked site is not recognised from inside another");
  assert.equal(p("a=1", "https://evilshop.example/", "https://evilshop.example/", ["shop.example"]), "");
  assert.equal(p("a=1", "nonsense", "", ["shop.example"]), "");
});
test("no box: the phone line is cut from other sites only", () => {
  assert.ok(E.phone("https://api-eu.mixpanel.com/track", "https://shop.example/"));
  assert.ok(!E.phone("https://mixpanel.com/app.js", "https://mixpanel.com/"));
  assert.ok(!E.phone("https://notmixpanel.com/", "https://shop.example/"));
  assert.ok(!E.phone("https://cdn.example/a.js", "https://shop.example/"));
});
test("drawers: never a ticked site's, nor a service it uses", () => {
  const seen = [["shop.example", "shop.example"], ["www.shop.example", "shop.example"], ["mail.kept.example", "mail.kept.example"], ["pay.example", "kept.example"], ["pay.example", "shop.example"],
    ["example.org", "example.org"], ["criteo.com", "kept.example"], ["notkept.example", ""], ["[::1]", ""], ["", ""]];
  assert.deepEqual(E.drawers(seen, ["kept.example"]), ["criteo.com", "example.org", "notkept.example", "shop.example", "www.shop.example"]);
  assert.ok(!E.drawers([["google.com", ""]], ["gemini.google.com"]).length, "a parent of a ticked site is left alone");
});
