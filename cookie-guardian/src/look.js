"use strict";
// Runs once in the open tab, only when the CluckingPrints tab is opened. Reads
// what any website can read, changes nothing and leaves nothing behind.
(() => {
  const n = navigator, page = window.wrappedJSObject;
  let gpu = "", tz = "";
  try { const g = document.createElement("canvas").getContext("webgl"); if (g) { gpu = String(g.getParameter(g.RENDERER)); const x = g.getExtension("WEBGL_lose_context"); if (x) x.loseContext(); } } catch { /* no WebGL */ }
  try { tz = String(page.Intl.DateTimeFormat().resolvedOptions().timeZone); } catch { tz = Intl.DateTimeFormat().resolvedOptions().timeZone; }
  return { vw: innerWidth, vh: innerHeight, sw: screen.width, sh: screen.height, langs: Array.from(n.languages, String), tz, cores: n.hardwareConcurrency, touch: n.maxTouchPoints, gpu,
    gpc: n.globalPrivacyControl === true, dnt: n.doNotTrack === "1" };
})();
