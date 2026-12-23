# Cookie Guardian 0.4.1

A Firefox extension that forgets everything except the sites you tick. Works on its own: no CLUCKBOX, CLUCKIFY or Sandboxie needed.

- Shows every cookie, grouped by site, with a short explanation
- Tick the sites to remember; **nothing is removed until you press the button and confirm**
- Known trackers are removed on ticked sites too
- Also empties the "drawers" of sites without a tick: localStorage, sessionStorage, IndexedDB and service workers
- Afterwards it counts which cookies are really gone
- **Graveyard:** a headstone for every known tracker, and one shared grave for the unknown
- **No box** (off until you turn it on): cookies may come in, but are not sent back
- **CluckingPrints:** shows what makes your browser stand out, and helps you look like everyone else

## CluckingPrints

Websites can recognise a browser without cookies, by its window, screen, fonts and settings. This tab shows some of what the open website can read, and marks what is unlike an untouched Firefox on an ordinary PC.

- **Put on normal clothes** really makes the window an ordinary size, and back again. Nothing is faked.
- **The recipe** is two lines for `about:config`. They make Firefox give the window size when a page asks for the screen, and should hide extra fonts. Language and time zone are left alone. Add-ons cannot set these, so you do it yourself.
- **Compare** with a fresh Firefox: open a website in a sandbox, copy the print there and paste it here. Every difference can give you away.

"Stands out" is a rule of thumb, **not** measured on real people. IP address, drawing (canvas) and much else is not shown. A screen exactly as big as the window can itself show that something is hidden. You get harder to pick out, not invisible.

The print is read once, when you open the tab, from the open website. It is never stored or sent.

## The no box

| | Site without a tick | Ticked site |
|---|---|---|
| Cookies sent back | none | all but known trackers |
| Calls to known trackers from the page | stopped | stopped |

It is strict on purpose: harmless cookies are held back too, so logins, baskets and "are you human?" checks fail on sites without a tick. Tick the site and reload.

It empties the `Cookie` header. A script on the page can still read the cookies that are open to scripts and send them another way, unless the call goes to a known tracker. IP address and fingerprint are not hidden.

## Try it

1. Download the zip. Do not unpack it.
2. Open `about:debugging#/runtime/this-firefox` in Firefox 140 or later.
3. **Load Temporary Add-on…** and choose the zip.

It disappears, with your ticks, when Firefox closes, because it is not signed yet.

## Privacy

- The extension's own rules forbid all network access (`connect-src 'none'`), and it has no server to talk to.
- Cookie values are looked at in memory only (does this look like an ID, or is it just "no"?) and never stored.
- Stored on your PC: the ticked sites, a total, and the graveyard (name and owner of known trackers, a number for the rest, **not** which site they came from; customer numbers inside a cookie name are cut off). A site's own cookie is only counted, because its name could tell where you were. Google, Facebook and Microsoft are the exception.

## Limits

- An extension cannot see which sites have a drawer. It empties the addresses it has seen since it started, those with cookies, and open tabs. Older ones without cookies are missed, and it can only say what it **asked** Firefox to empty.
- A service that a ticked site also uses keeps its drawer. The cache and the Cache API are not touched.
- The no box knows about 40 tracker domains. An ad blocker such as uBlock Origin or AdGuard knows far more, so keep it. With the no box off, a removed cookie may already have been used.
- "Maybe login" is a guess from the name (and whether the value is just "no"). Only your tick decides.
- Names come from a short list of our own and the [Open Cookie Database](https://github.com/jkwakman/Open-Cookie-Database) (Apache-2.0). The database only recognises; it never decides what goes on a ticked site. Unknown means unknown, not safe.
- Private windows are not touched.

## Test

`node --test test/*.test.js`, and `test/firefox.e2e.js` and `test/prints.e2e.js` for a real Firefox (see the top of the files).

CluckingPrints was tested in Firefox 162 on Linux with a pretend 3440 × 1440 screen: measuring, resizing and the screen part of the recipe. The owner has seen measuring, resizing and the screen part of the recipe work on Windows 11, in Windows Sandbox. **Not yet tested:** an ordinary (not sandboxed) Windows and whether the recipe hides fonts.
