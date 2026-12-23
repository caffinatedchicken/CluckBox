"use strict";
// CluckingPrints in a real Firefox on a pretend 3440x1440 screen. Uses the real
// toolbar window. Run it like firefox.e2e.js; nothing is sent to the internet.
const http = require("http"), fs = require("fs"), path = require("path"), assert = require("assert"), { execFileSync } = require("child_process");
const { Builder } = require("selenium-webdriver"), firefox = require("selenium-webdriver/firefox");
const Prints = require("../src/prints.js");
Object.assign(process.env, { MOZ_REMOTE_ALLOW_SYSTEM_ACCESS: "1", MOZ_HEADLESS_WIDTH: "3440", MOZ_HEADLESS_HEIGHT: "1440" });
const SRC = path.join(__dirname, "../src"), PICS = process.argv[2], ID = "cookie-guardian@bawk.invalid";
const ok = m => console.log("ok   " + m);
const server = http.createServer((q, r) => { r.writeHead(200, { "Content-Type": "text/html", "Content-Security-Policy": "default-src 'none'" }); r.end("<title>site</title><h1>site</h1>"); });

async function session(prefs, work) {
  const xpi = path.join(fs.mkdtempSync("/tmp/cp-"), "cg.xpi"); execFileSync("zip", ["-qr", xpi, "."], { cwd: SRC });
  const o = new firefox.Options().addArguments("-headless", "--width=3440", "--height=1400").setBinary(process.env.FIREFOX);
  const all = { "network.proxy.type": 1, "network.proxy.http": "127.0.0.1", "network.proxy.http_port": server.address().port, "intl.accept_languages": "da, en-US, en", ...prefs };
  for (const [k, v] of Object.entries(all)) o.setPreference(k, v);
  const d = await new Builder().forBrowser("firefox").setFirefoxOptions(o).setFirefoxService(new firefox.ServiceBuilder(process.env.GECKODRIVER)).build();
  try {
    await d.manage().setTimeouts({ script: 20000 }); await d.installAddon(xpi, true);
    // Opens the toolbar window, runs `js` inside it, returns its result and a picture.
    const popup = async (js, wait = 1500) => {
      await d.setContext("chrome");
      const r = await d.executeAsyncScript(`const [js,wait,done]=arguments;(async()=>{
        const w=Services.wm.getMostRecentWindow("navigator:browser"),sleep=t=>new Promise(r=>w.setTimeout(r,t));
        const {ExtensionParent}=ChromeUtils.importESModule("resource://gre/modules/ExtensionParent.sys.mjs");
        const find=()=>[...w.document.querySelectorAll("browser")].find(x=>x.currentURI&&x.currentURI.spec.endsWith("guardian.html"));
        if(!find()){ExtensionParent.apiManager.global.browserActionFor(ExtensionParent.GlobalManager.getExtension("${ID}")).openPopup(w,false);await sleep(1800);}
        const b=find(); if(!b) return done({error:"no popup"});
        b.messageManager.addMessageListener("t:out",function f(m){b.messageManager.removeMessageListener("t:out",f);w.__out=m.data});
        w.__out=undefined;
        b.messageManager.loadFrameScript("data:application/javascript,"+encodeURIComponent("(async()=>{const document=content.document,sleep=t=>new Promise(r=>content.setTimeout(r,t));let v;try{v=await(async()=>{"+js+"})()}catch(e){v={error:String(e)}}sendAsyncMessage('t:out',v)})()"),false);
        for(let i=0;i<60&&w.__out===undefined;i++) await sleep(100);
        await sleep(wait); let pic="";
        const live=find(); if(live){const q=live.getBoundingClientRect(),bmp=await live.browsingContext.currentWindowGlobal.drawSnapshot(new w.DOMRect(0,0,q.width,q.height),1.5,"white");
          const c=w.document.createElementNS("http://www.w3.org/1999/xhtml","canvas");c.width=bmp.width;c.height=bmp.height;c.getContext("2d").drawImage(bmp,0,0);pic=c.toDataURL().split(",")[1];}
        done({out:w.__out,pic});
      })().catch(e=>done({error:String(e)}))`, js, wait);
      await d.setContext("content"); assert.ok(!r.error, r.error); assert.ok(!(r.out && r.out.error), r.out && r.out.error); return r;
    };
    const close = async () => { await d.setContext("chrome"); await d.executeScript(`for(const p of Services.wm.getMostRecentWindow("navigator:browser").document.querySelectorAll("panel[open],panel")) if(p.hidePopup) p.hidePopup()`); await d.setContext("content"); await d.sleep(400); };
    const pic = (n, r) => { if (PICS && r.pic) fs.writeFileSync(path.join(PICS, n + ".png"), r.pic, "base64"); };
    await work({ d, popup, close, pic });
  } finally { await d.quit(); }
}
const OPEN = `document.getElementById("tabPrints").click(); for(let i=0;i<40&&!document.querySelector("#prints .print, #prints .muted");i++) await sleep(100);`;
const READ = OPEN + `return {sum:(document.getElementById("oddCount")||{}).textContent, odd:[...document.querySelectorAll(".print.odd b")].map(e=>e.textContent), text:document.getElementById("prints").textContent, sizes:[...document.querySelectorAll("[data-size]")].map(e=>e.dataset.size), wide:document.documentElement.scrollWidth>document.documentElement.clientWidth};`;
const page = d => d.executeScript("return {vw:innerWidth,vh:innerHeight,sw:screen.width,sh:screen.height,left:document.documentElement.outerHTML.length}");

(async () => {
  await new Promise(r => server.listen(0, "127.0.0.1", r));
  try {
    await session({}, async ({ d, popup, close, pic }) => {
      await d.get("http://site.test/"); const a = await page(d); assert.equal(a.sw, 3440); assert.ok(a.vw > 3300, "window is wide: " + a.vw);
      let r = await popup(READ); pic("1-ultrabred", r);
      assert.ok(r.out.odd.includes("Vindue") && r.out.odd.includes("Skærm"), r.out.odd.join()); ok("the ultrawide stands out: " + r.out.sum + " " + r.out.odd);
      assert.match(r.out.text, new RegExp(`${a.vw} × ${a.vh}`)); ok("shows what the page really sees");
      assert.equal((await page(d)).left, a.left); ok("leaves nothing in the page");
      assert.deepEqual(r.out.sizes, ["S", "M", "L", "XL"]); assert.ok(!r.out.wide); ok("offers the sizes that fit, no sideways scrolling");
      r = await popup(OPEN + `document.querySelector("#prints").parentNode.scrollTop=99999; document.querySelector("#compare summary").click(); const f=document.getElementById("otherPrint"); f.value=${JSON.stringify(Prints.pack({ vw: 1920, vh: 940, sw: 1920, sh: 1080, zoom: 1, langs: ["da", "<b>en</b>"], tz: "Europe/Copenhagen", cores: 4 }))}; f.dispatchEvent(new content.Event("input",{bubbles:true})); await sleep(300); document.querySelector("#prints").parentNode.scrollTop=99999; return {n:document.querySelectorAll("#compare .print").length, bold:document.querySelectorAll("#compare .value b").length, text:document.getElementById("compare").textContent};`); pic("2-sammenlign", r);
      assert.ok(r.out.n >= 2); assert.equal(r.out.bold, 0); assert.match(r.out.text, /<b>en<\/b>/); ok("compares with a pasted print, as plain text: " + r.out.n + " differences");
      await popup(OPEN + `document.querySelector("[data-size=L]").click(); return 1;`, 1500); await close();
      const b = await page(d); assert.ok(Math.abs(b.vw - 1920) <= 2, "page width " + b.vw); ok(`normal clothes on: the page is ${b.vw} × ${b.vh}`);
      r = await popup(READ); pic("3-normalt-toej", r); assert.ok(!r.out.odd.includes("Vindue")); assert.ok(r.out.odd.includes("Skærm")); ok("only the screen is left: " + r.out.odd);
      await popup(OPEN + `for(let i=0;i<30&&!document.getElementById("sizeBack");i++) await sleep(100); document.getElementById("sizeBack").click(); return 1;`, 1500); await close();
      const c = await page(d); assert.ok(Math.abs(c.vw - a.vw) <= 2, `${c.vw} is not ${a.vw}`); ok("and back to the wide one");
      await d.get("about:support"); r = await popup(READ); assert.match(r.out.text, /almindelig hjemmeside/); ok("Firefox' own pages: says so");
    });
    const recipe = Object.fromEntries(Prints.RECIPE.map(([k, v]) => [k, v === "true" ? true : v]));
    await session(recipe, async ({ d, popup, close, pic }) => {
      await d.get("http://site.test/"); const a = await page(d); assert.deepEqual([a.sw, a.sh], [a.vw, a.vh]); ok(`with the recipe the page gets ${a.sw} × ${a.sh} as its screen`);
      assert.equal(await d.executeScript("return matchMedia('(device-width: 3440px)').matches && innerWidth !== 3440"), false); ok("style rules cannot see the real screen either");
      assert.equal(await d.executeScript("return navigator.languages.join()"), "da,en-US,en"); ok("the language is untouched");
      await popup(OPEN + `document.querySelector("[data-size=L]").click(); return 1;`, 1500); await close();
      const r = await popup(READ); pic("4-med-opskrift", r); assert.ok(!r.out.odd.includes("Vindue") && !r.out.odd.includes("Skærm")); ok("recipe and normal clothes: " + r.out.sum + " " + r.out.odd);
      console.log("ALL OK in Firefox " + (await d.getCapabilities()).get("browserVersion"));
    });
  } finally { server.close(); }
})().catch(e => { console.error("FAILED", e.message); process.exit(1); });
