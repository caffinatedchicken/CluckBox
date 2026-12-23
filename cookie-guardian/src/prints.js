"use strict";
// CluckingPrints: what makes this browser easy to pick out of the crowd.
// Pure rules, no browser calls. "odd" means "unlike an untouched Firefox on an
// ordinary PC". It is a rule of thumb, never a measured rarity.
const Prints = (() => {
  // Page area widths come from ordinary screens with a maximised window.
  const SIZES = { S: [1366, 728], M: [1536, 824], L: [1920, 1040], XL: [2560, 1400] };
  const SCREENS = new Set(["1366x768", "1536x864", "1920x1080", "2560x1440", "1920x1200", "1280x720", "1440x900", "1600x900", "1680x1050", "1707x960", "1280x800", "1280x1024", "2560x1600", "3840x2160", "2048x1152"]);
  // Fonts that come with programs, not with Windows itself.
  const FONTS = ["Aptos", "Century Gothic", "Garamond", "Bookman Old Style", "Gill Sans MT", "Open Sans", "Roboto", "Lato", "Montserrat", "Poppins", "Inter", "Raleway", "Oswald", "Source Sans Pro", "Source Code Pro",
    "Fira Code", "Fira Sans", "JetBrains Mono", "Hack", "Inconsolata", "Ubuntu", "Noto Sans", "DejaVu Sans", "Liberation Sans", "Linux Libertine G", "Gentium Basic", "Helvetica Neue", "Futura", "Avenir", "Proxima Nova", "Gotham",
    "Myriad Pro", "Minion Pro", "Adobe Garamond Pro", "Trajan Pro", "Bebas Neue", "Comic Neue", "OpenDyslexic", "Atkinson Hyperlegible", "Meslo LG M", "Segoe Print Bold"];
  const KEYS = ["window", "screen", "zoom", "langs", "tz", "fonts", "signals", "touch", "cores", "gpu"];
  const BORROWED = new Set(["screen", "tz", "cores", "gpu", "touch"]); // a sandbox or virtual PC has its own

  const num = (x, max = 100000) => (Number.isFinite(x) && x >= 0 && x <= max ? Math.round(x * 100) / 100 : 0);
  const str = x => (typeof x === "string" ? x.slice(0, 200) : "");
  const list = x => (Array.isArray(x) ? x.slice(0, 80).map(str).filter(Boolean) : []);
  // Everything measured on a page, or pasted in, goes through here.
  const tidy = r => { r = r && typeof r === "object" ? r : {}; return {
    vw: num(r.vw), vh: num(r.vh), sw: num(r.sw), sh: num(r.sh), zoom: num(r.zoom, 10) || 1, langs: list(r.langs), tz: str(r.tz),
    cores: num(r.cores, 1024), touch: num(r.touch, 256), gpu: str(r.gpu), fonts: list(r.fonts).sort(), gpc: r.gpc === true, dnt: r.dnt === true }; };

  const hidden = p => p.sw > 0 && Math.abs(p.sw - p.vw * p.zoom) <= 2 && Math.abs(p.sh - p.vh * p.zoom) <= 2;
  const value = {
    window: p => `${Math.round(p.vw * p.zoom)} × ${Math.round(p.vh * p.zoom)}`,
    screen: p => `${p.sw} × ${p.sh}`,
    zoom: p => `${Math.round(p.zoom * 100)} %`,
    langs: p => p.langs.join(", ") || "–",
    tz: p => p.tz || "–",
    fonts: p => p.fonts.join(", ") || "–",
    signals: p => [p.gpc && "Global Privacy Control", p.dnt && "Do Not Track"].filter(Boolean).join(", ") || "–",
    touch: p => String(p.touch), cores: p => (p.cores ? String(p.cores) : "–"), gpu: p => p.gpu || "–"
  };
  const base = l => l.toLowerCase().split("-")[0];
  const judge = {
    window: p => (p.vh && p.vw / p.vh > 2.3 ? "wide" : ""),
    screen: p => (hidden(p) ? "hidden" : SCREENS.has(`${p.sw}x${p.sh}`) ? "" : "rare"),
    zoom: p => (Math.abs(p.zoom - 1) > 0.01 ? "zoomed" : ""),
    langs: p => (p.langs.some(l => base(l) !== "en" && base(l) !== base(p.langs[0])) ? "extra" : ""),
    tz: p => (/^(UTC|Etc\/|Atlantic\/Reykjavik)/.test(p.tz) && p.langs[0] && !/^(is|en)/i.test(p.langs[0]) ? "utc" : p.tz && base(p.langs[0] || "") === "da" && !DANISH.test(p.tz) ? "abroad" : ""),
    fonts: p => (p.fonts.length ? "extra" : ""),
    signals: p => (p.gpc || p.dnt ? "sent" : "")
  };
  // Windows shares one time zone between Copenhagen, Paris and others, and Firefox
  // picks the city from the country Windows is set to.
  const DANISH = /^(Europe\/Copenhagen|Atlantic\/Faroe|America\/(Nuuk|Godthab|Danmarkshavn|Scoresbysund|Thule))$/;
  // ok, odd, or info (shown, not judged)
  function assess(raw) {
    const p = tidy(raw);
    return KEYS.map(key => {
      const why = judge[key] ? judge[key](p) : "";
      return { key, value: value[key](p), why, state: !judge[key] ? "info" : why && why !== "hidden" ? "odd" : "ok" };
    });
  }
  const pack = raw => JSON.stringify({ cluckingprints: 1, print: tidy(raw) });
  function unpack(text) {
    if (typeof text !== "string" || text.length > 20000) return null;
    try { const o = JSON.parse(text); return o && o.cluckingprints === 1 && o.print ? tidy(o.print) : null; } catch { return null; }
  }
  const compare = (mine, other) => KEYS.filter(k => value[k](tidy(mine)) !== value[k](tidy(other)))
    .map(key => ({ key, mine: value[key](tidy(mine)), other: value[key](tidy(other)), borrowed: BORROWED.has(key) }));
  const fitting = (w, h) => Object.keys(SIZES).filter(k => SIZES[k][0] <= w && SIZES[k][1] <= h);

  // For about:config. An extension is not allowed to set these itself.
  const RECIPE = [["privacy.fingerprintingProtection", "true"],
    ["privacy.fingerprintingProtection.overrides", "+ScreenRect,+ScreenAvailRect,+CSSDeviceSize,+WindowOuterSize,+WindowScreenXY,+WindowInnerScreenXY,+MouseEventScreenPoint,+FontVisibilityLangPack"]];
  return { SIZES, FONTS, RECIPE, tidy, assess, pack, unpack, compare, fitting };
})();
if (typeof module !== "undefined") module.exports = Prints;
