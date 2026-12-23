"use strict";
const test = require("node:test"), assert = require("node:assert");
const P = require("../src/prints.js");
const misc = { vw: 1920, vh: 950, sw: 1920, sh: 1080, zoom: 1, langs: ["da", "en-US", "en"], tz: "Europe/Copenhagen", cores: 8, touch: 0, gpu: "x", fonts: [], gpc: false, dnt: false };
const odd = o => P.assess({ ...misc, ...o }).filter(r => r.state === "odd").map(r => r.key).join();
test("an ordinary PC does not stand out", () => assert.equal(odd({}), ""));
test("an ultrawide does, twice", () => assert.equal(odd({ vw: 3440, vh: 1310, sw: 3440, sh: 1440 }), "window,screen"));
test("a hidden screen is fine, a wide window still is not", () => {
  assert.equal(odd({ vw: 1920, vh: 940, sw: 1920, sh: 940 }), "");
  assert.equal(odd({ vw: 3440, vh: 1310, sw: 3440, sh: 1310 }), "window");
});
test("each stripe", () => {
  assert.equal(odd({ zoom: 1.1, vw: 1745, vh: 864 }), "zoom"); assert.equal(odd({ langs: ["da", "en", "pl"] }), "langs");
  assert.equal(odd({ langs: ["da-DK", "da", "en"] }), ""); assert.equal(odd({ tz: "UTC" }), "tz"); assert.equal(odd({ tz: "Europe/Paris" }), "tz"); assert.equal(odd({ tz: "Atlantic/Faroe" }), ""); assert.equal(odd({ tz: "Europe/Paris", langs: ["fr", "en"] }), ""); assert.equal(odd({ tz: "Europe/Paris", langs: [] }), ""); assert.equal(odd({ fonts: ["Hack"] }), "fonts"); assert.equal(odd({ gpc: true }), "signals");
});
test("a print survives the trip, and rubbish does not", () => {
  assert.deepEqual(P.compare(misc, P.unpack(P.pack(misc))), []);
  for (const x of ["", "x", "{}", "null", '{"cluckingprints":1}', "x".repeat(30000)]) assert.equal(P.unpack(x), null);
  const evil = P.unpack('{"cluckingprints":1,"print":{"vw":"<b>","langs":[{}, "da"],"fonts":"x","gpu":["a"],"cores":-1}}');
  assert.equal(evil.vw, 0); assert.deepEqual(evil.langs, ["da"]); assert.deepEqual(evil.fonts, []); assert.equal(evil.gpu, ""); assert.equal(evil.cores, 0);
});
test("differences are listed, and what a sandbox borrows is marked", () => {
  const d = P.compare(misc, { ...misc, cores: 4, fonts: ["Hack"] });
  assert.deepEqual(d.map(x => [x.key, x.borrowed]), [["fonts", false], ["cores", true]]);
});
test("only sizes that fit are offered", () => { assert.deepEqual(P.fitting(3440, 1400), ["S", "M", "L", "XL"]); assert.deepEqual(P.fitting(1920, 1040), ["S", "M", "L"]); });
