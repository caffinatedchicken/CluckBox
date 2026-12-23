"use strict";
// The CluckingPrints tab. Nothing is stored: a print is itself something that
// can point at one person.
let mine = null, other = null;

function fontsHere() {
  // Measured in this window, so fonts a website brings along do not count.
  const c = document.createElement("canvas").getContext("2d"), text = "mmmmMMWWlli10@æøå", bases = ["monospace", "serif", "sans-serif"];
  const width = f => { c.font = `72px ${f}`; return c.measureText(text).width; };
  const plain = bases.map(width);
  return Prints.FONTS.filter(f => bases.every((b, i) => width(`"${f}", ${b}`) !== plain[i]));
}

async function measure() {
  const [tab] = await browser.tabs.query({ active: true, currentWindow: true });
  try {
    const [seen] = await browser.tabs.executeScript(tab.id, { file: "/look.js", runAt: "document_end" });
    if (!seen || !seen.vw) return null; // some pages answer with nothing instead of an error
    return Prints.tidy({ ...seen, zoom: await browser.tabs.getZoom(tab.id), fonts: fontsHere() });
  } catch { return null; } // Firefox' own pages and addons.mozilla.org are off limits
}

function copyButton(text, label) {
  const b = el("button", "small", label || T.copy);
  b.onclick = () => guard(async () => { await navigator.clipboard.writeText(text); b.textContent = T.copied; });
  return b;
}

function drawRow(r) {
  const box = el("div", "print " + r.state), head = el("div", "top");
  head.append(el("b", "", T.p[r.key]), el("span", "badge", T.pState[r.state]));
  box.append(head, el("p", "value", r.value));
  const tip = T.pWhy[r.key] && T.pWhy[r.key][r.why];
  if (tip) box.append(el("p", "muted", tip));
  return box;
}

async function drawSizes() {
  const box = el("div", "note"), row = el("div", "sizes");
  box.append(el("b", "", T.pClothes), el("p", "muted", T.pClothesHint));
  for (const k of Prints.fitting(screen.availWidth, screen.availHeight)) {
    const b = el("button", "small", `${T.pSize[k]} · ${Prints.SIZES[k][0]}`); b.dataset.size = k;
    b.onclick = () => guard(() => browser.runtime.sendMessage({ size: k }));
    row.append(b);
  }
  if (await browser.runtime.sendMessage("resized")) {
    const b = el("button", "small", T.pBack); b.id = "sizeBack";
    b.onclick = () => guard(() => browser.runtime.sendMessage({ size: "back" }));
    row.append(b);
  }
  box.append(row);
  return box;
}

function drawRecipe() {
  const box = el("details", "note"); box.append(el("summary", "", T.pRecipe), el("p", "muted", T.pRecipeHint));
  for (const [name, val] of Prints.RECIPE) {
    const line = el("div", "pref"); line.append(el("code", "", name), copyButton(name), el("code", "", val), copyButton(val)); box.append(line);
  }
  box.append(el("p", "muted", T.pRecipeCost));
  return box;
}

function drawCompare() {
  const box = el("details", "note"); box.id = "compare"; box.open = !!other;
  const field = el("textarea"), err = el("p", "go"), out = el("div"); field.id = "otherPrint"; field.rows = 3; err.setAttribute("role", "status");
  field.setAttribute("aria-label", T.pPaste); field.placeholder = T.pPaste;
  const list = () => {
    if (!other) return out.replaceChildren();
    const diff = Prints.compare(mine, other);
    out.replaceChildren(el("p", "", diff.length ? say(T.pDiff, { n: diff.length }) : T.pSame), ...diff.map(d => {
      const e = el("div", "print"); e.append(el("b", "", T.p[d.key]), el("p", "value", `${T.pMine}: ${d.mine}`), el("p", "value", `${T.pOther}: ${d.other}`));
      if (d.borrowed) e.append(el("p", "muted", T.pBorrowed));
      return e;
    }));
  };
  field.oninput = () => { other = Prints.unpack(field.value.trim()); err.textContent = field.value.trim() && !other ? T.pBad : ""; list(); };
  const copy = copyButton(Prints.pack(mine), T.pCopy); copy.id = "copyPrint";
  box.append(el("summary", "", T.pCompare), el("p", "muted", T.pCompareHint), copy, field, err, out);
  list();
  return box;
}

async function drawPrints() {
  mine = await measure();
  if (!mine) return $("prints").replaceChildren(el("p", "muted", T.pNoSite), await drawSizes());
  const rows = Prints.assess(mine), odd = rows.filter(r => r.state === "odd");
  const top = el("p", "sum", odd.length ? say(T[odd.length === 1 ? "pOdd1" : "pOdd"], { n: odd.length }) : T.pNone); top.id = "oddCount";
  $("prints").replaceChildren(top, await drawSizes(), ...odd.map(drawRow), ...rows.filter(r => r.state !== "odd").map(drawRow), drawRecipe(), drawCompare(), el("p", "muted", T.pLimits));
}
