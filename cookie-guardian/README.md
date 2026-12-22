# Cookie Guardian 0.1.2

A Firefox extension that forgets everything except the sites you tick. Works on its own: no CLUCKBOX, CLUCKIFY or Sandboxie needed.

- Shows every cookie, grouped by site, with a short explanation
- Tick the sites to remember; **nothing is removed until you press the button and confirm**
- Known trackers are removed on ticked sites too
- Afterwards it counts what is really gone
- **Graveyard:** a headstone for every known tracker, and one shared grave for the unknown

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

- Cookies only. Other storage (localStorage, IndexedDB, cache) is untouched.
- It cleans up; it does not stop trackers while you browse. Use uBlock Origin or similar for that. A removed cookie may already have been used.
- "Maybe login" is a guess from the name (and whether the value is just "no"). Only your tick decides.
- Names come from a short list of our own and the [Open Cookie Database](https://github.com/jkwakman/Open-Cookie-Database) (Apache-2.0). The database only recognises; it never decides what goes on a ticked site. Unknown means unknown, not safe.
- Private windows are not touched.

## Test

`node --test test/*.test.js`, and `test/firefox.e2e.js` for a real Firefox (see the top of the file).
