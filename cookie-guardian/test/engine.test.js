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
