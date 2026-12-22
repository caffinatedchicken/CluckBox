"use strict";
// Runs the extension in a real Firefox against small local websites.
//   FIREFOX=/path/to/firefox GECKODRIVER=/path/to/geckodriver node test/firefox.e2e.js [folder for pictures]
// Needs the npm package selenium-webdriver. All test domains go through a
// local proxy, so nothing is sent to the internet.
const http = require("http"), fs = require("fs"), path = require("path"), assert = require("assert"), { execFileSync } = require("child_process");
const { Builder, By } = require("selenium-webdriver"), firefox = require("selenium-webdriver/firefox");
process.env.MOZ_REMOTE_ALLOW_SYSTEM_ACCESS = "1"; // test only: lets the test open the toolbar window
const SRC = path.join(__dirname, "../src"), PICS = process.argv[2];
const YEARS = "; Max-Age=34000000", SECRET = "PLANTEDsecret0123456789abcdef";

const pages = {
  "code.test": ["user_session=" + SECRET + YEARS + "; HttpOnly", "theme=dark" + YEARS, "_ga_SITE12345=GA1.1.123.456" + YEARS],
  "shop.test": ["PHPSESSID=" + SECRET, "_fbp=fb.1.2.3" + YEARS, "cart=3" + YEARS, "<b>x</b>=1" + YEARS],
  "sub.code.test": ["lang=da; Domain=code.test" + YEARS],
  "ad.criteo.com": ["uid=" + SECRET + YEARS]
};
const asked = [];
const server = http.createServer((q, r) => {
  const host = new URL(q.url, "http://" + q.headers.host).hostname;
  asked.push({ host, cookie: q.headers.cookie || "" });
  if (!pages[host] || q.url.endsWith("favicon.ico")) { r.writeHead(404); return r.end(); }
  r.writeHead(200, { "Content-Type": "text/html", "Set-Cookie": pages[host] });
  r.end(`<title>${host}</title><h1>${host}</h1>` + (host === "shop.test" && !q.url.includes("look") ? '<iframe src="http://ad.criteo.com/"></iframe><script>localStorage.x=1</script>' : "") + (host === "code.test" && !q.url.includes("look") ? "<script>localStorage.y=1</script>" : ""));
});

(async () => {
  await new Promise(r => server.listen(0, "127.0.0.1", r));
  const port = server.address().port, xpi = path.join(fs.mkdtempSync("/tmp/cg-"), "cg.xpi");
  execFileSync("zip", ["-qr", xpi, "."], { cwd: SRC });
  const o = new firefox.Options().addArguments("-headless").setBinary(process.env.FIREFOX);
  for (const [k, v] of Object.entries({ "network.proxy.type": 1, "network.proxy.http": "127.0.0.1", "network.proxy.http_port": port, "network.proxy.ssl": "127.0.0.1", "network.proxy.ssl_port": port,
    "network.proxy.allow_hijacking_localhost": true, "intl.accept_languages": "da, en", "extensions.webextensions.uuids": JSON.stringify({ "cookie-guardian@bawk.invalid": "11111111-2222-3333-4444-555555555555" }) })) o.setPreference(k, v);
  const d = await new Builder().forBrowser("firefox").setFirefoxOptions(o).setFirefoxService(new firefox.ServiceBuilder(process.env.GECKODRIVER)).build();
  const ok = m => console.log("ok   " + m);
  try {
    await d.installAddon(xpi, true);
    const visit = async () => { for (const h of ["code.test", "sub.code.test", "shop.test"]) { await d.get(`http://${h}/`); await d.sleep(300); } };
    const guardian = async () => { // Firefox lets only itself open an extension page
      await d.setContext("chrome");
      await d.executeScript(`const w=Services.wm.getMostRecentWindow("navigator:browser");
        w.gBrowser.selectedBrowser.fixupAndLoadURIString("moz-extension://11111111-2222-3333-4444-555555555555/guardian.html",{triggeringPrincipal:Services.scriptSecurityManager.getSystemPrincipal()})`);
      await d.setContext("content"); await d.sleep(1200);
    };
    const text = id => d.findElement(By.id(id)).getText();
    const pic = async n => { if (PICS) fs.writeFileSync(path.join(PICS, n + ".png"), await d.findElement(By.css("body")).takeScreenshot(), "base64"); };
    const stored = () => d.executeAsyncScript("const f=arguments[0];browser.storage.local.get(null).then(x=>f(JSON.stringify(x)))");
    const names = () => d.executeAsyncScript("const f=arguments[0];browser.cookies.getAll({firstPartyDomain:null,partitionKey:{}}).then(x=>f(x.map(c=>c.name).sort().join()))");

    await visit(); await guardian();
    const before = await names();
    await d.get("http://shop.test/look"); assert.equal(await d.executeScript("return localStorage.x"), "1"); ok("the shop has something in its drawer"); await guardian();
    assert.match(before, /_fbp/); assert.match(before, /uid/, "separated third-party cookie is seen");
    assert.match(await text("count"), /^9 cookies/); ok("sees all cookies, also the separated third-party one: " + before);
    await pic("1-foer");
    assert.equal(await d.executeScript("return document.querySelectorAll('.items b b, .name b').length"), 0); ok("a cookie name with HTML in it stays text");

    await d.findElement(By.css("input[data-site='code.test']")).click(); await d.sleep(300);
    await d.findElement(By.xpath("//button[.//span[text()='code.test']]")).click(); await d.sleep(200); await pic("2-valgt");
    assert.equal(await names(), before); ok("ticking and looking removes nothing");
    await d.findElement(By.id("bury")).click(); await pic("3-spoerg");
    assert.equal(await names(), before); ok("asks first");
    await d.findElement(By.id("no")).click(); assert.equal(await names(), before); ok("cancel removes nothing");
    await d.findElement(By.id("bury")).click(); await d.findElement(By.id("yes")).click(); await d.sleep(700);
    assert.equal(await names(), "lang,theme,user_session"); ok("only the ticked site is left, and its tracker is gone");
    assert.match(await text("message"), /^6 cookies .*Smell\. Bad\. Firefox er også bedt om at tømme skufferne\.$/); ok("message: " + await text("message")); await pic("4-efter");

    await d.findElement(By.id("tabGrave")).click(); await d.sleep(300); await pic("5-kirkegaard");
    assert.equal((await d.findElements(By.css(".stone"))).length, 4); ok("three headstones and the unknown cookie");
    assert.match(await d.findElement(By.css(".unknown")).getText(), /\b2\b/); ok("two unknown, the login is not one of them");
    const s = await stored();
    assert.ok(!s.includes(SECRET) && !s.includes("SITE12345") && !s.includes("shop.test") && !s.includes("PHPSESSID")); ok("nothing stored about values or visited sites: " + s);

    const drawer = async (h, k) => { await d.get(`http://${h}/look`); return d.executeScript(`return localStorage.${k} || ""`); };
    assert.equal(await drawer("code.test", "y"), "1"); ok("the ticked site keeps its drawer");
    assert.equal(await drawer("shop.test", "x"), ""); ok("the shop's drawer is empty");
    await guardian(); await d.findElement(By.id("bury")).click(); await d.findElement(By.id("yes")).click(); await d.sleep(500);
    asked.length = 0; await d.get("http://code.test/");
    assert.match(asked.find(a => a.host === "code.test").cookie, /user_session/); ok("still logged in on the ticked site");
    asked.length = 0; await d.get("http://shop.test/"); await d.sleep(300);
    assert.equal(asked.find(a => a.host === "shop.test").cookie, ""); assert.equal(asked.find(a => a.host === "ad.criteo.com").cookie, ""); ok("the shop and the tracker do not get their cookies back");

    await guardian();
    const err = await d.executeAsyncScript("const f=arguments[0];fetch('http://code.test/phone-home').then(()=>f('OUT'),e=>f('blocked'))");
    assert.equal(err, "blocked"); assert.ok(!asked.some(a => a.host === "code.test")); ok("the extension itself cannot phone home");

    // The no box.
    await visit(); asked.length = 0; await visit();
    assert.match(asked.find(a => a.host === "shop.test").cookie, /cart=3/); ok("no box off: the shop gets its cookies as usual");
    await guardian(); await d.findElement(By.id("doorBox")).click(); await d.sleep(500); await pic("7-nejboks");
    asked.length = 0; await visit(); await visit();
    const said = h => asked.filter(a => a.host === h).map(a => a.cookie).join("|");
    assert.match(said("shop.test"), /^\|+$/); ok("no box on: the shop gets nothing back, twice");
    assert.ok(!asked.some(a => a.host === "ad.criteo.com")); ok("no box on: the tracker is never called");
    assert.match(said("code.test"), /user_session/); assert.ok(!/_ga/.test(said("code.test"))); ok("no box on: the ticked site gets its login, not the tracker");
    await guardian(); assert.match(await names(), /cart/); assert.match(await text("doorText"), /nej [1-9]\d* gange, klippet 2 opkald/); ok("cookies came in, none came out: " + await text("doorText")); await pic("8-talt");
    assert.ok(!(await stored()).includes("shop.test")); ok("still nothing stored about visited sites");
    await d.findElement(By.id("doorBox")).click(); await d.sleep(400); asked.length = 0; await d.get("http://shop.test/");
    assert.match(asked.find(a => a.host === "shop.test").cookie, /cart=3/); ok("off again: back to normal");

    // The real toolbar window, with a website open.
    await d.get("http://code.test/"); await d.setContext("chrome");
    const popup = await d.executeAsyncScript(`const done=arguments[0];(async()=>{
      const w=Services.wm.getMostRecentWindow("navigator:browser");
      const {ExtensionParent}=ChromeUtils.importESModule("resource://gre/modules/ExtensionParent.sys.mjs");
      const ext=ExtensionParent.GlobalManager.getExtension("cookie-guardian@bawk.invalid");
      ExtensionParent.apiManager.global.browserActionFor(ext).openPopup(w,false);
      await new Promise(r=>w.setTimeout(r,2500));
      const b=[...w.document.querySelectorAll("browser")].find(x=>x.currentURI&&x.currentURI.spec.endsWith("guardian.html"));
      if(!b) return done(["no popup"]);
      const r=b.getBoundingClientRect();
      const bmp=await b.browsingContext.currentWindowGlobal.drawSnapshot(new w.DOMRect(0,0,r.width,r.height),1,"white");
      const c=w.document.createElementNS("http://www.w3.org/1999/xhtml","canvas");c.width=bmp.width;c.height=bmp.height;c.getContext("2d").drawImage(bmp,0,0);
      done(["popup",Math.round(r.width)+"x"+Math.round(r.height),c.toDataURL().split(",")[1]]);
    })().catch(e=>done(["error "+e]))`);
    await d.setContext("content");
    assert.equal(popup[0], "popup", popup[0]); ok("toolbar window opens: " + popup[1]);
    if (PICS) fs.writeFileSync(path.join(PICS, "6-vindue.png"), popup[2], "base64");
    console.log("ALL OK in Firefox " + (await d.getCapabilities()).get("browserVersion"));
  } finally { await d.quit(); server.close(); }
})().catch(e => { console.error("FAILED", e.message); process.exit(1); });
