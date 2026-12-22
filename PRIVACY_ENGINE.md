# Cookie Guardian and Supercookie Guardian

_Status: proposal, no code · 2026-12-21 · evidence in [RESEARCH.md](RESEARCH.md) §6–7_

One browser extension, Firefox first. It works without CLUCKBOX and without CLUCKIFY.

## 1. Principles

1. **Use what the browser already does.** Firefox separates third-party cookies and storage by itself. The extension adds what is missing: understanding, choice and selective memory.
2. **Explain every decision.** No score without reasons in plain language.
3. **Unknown is not bad.** Unknown stays "Unknown".
4. **Observe first.** Nothing is blocked until the user switches it on.
5. **Cookie values never leave the browser**, never reach a log, and are not stored by the extension.
6. **Do not rebuild uBlock Origin.** Blocking ads and trackers by list is solved. Recommend it.

## 2. What is possible in each browser

| | Firefox | Chrome / Edge |
|---|---|---|
| Stop one cookie in a response header before it is stored | **Yes** | No, for normal extensions |
| Stop all cookies in responses from a listed address | Yes | Yes, by fixed rules |
| Cookie written by page script (`document.cookie`) | Removed **after** it is written | Removed after |
| Remove at the end of the session | Yes | Yes |
| Block third-party cookies as a whole | Browser setting | Browser setting |
| Separate identities in one window | Containers | Separate profiles |

"Removed after" leaves a short window in which the page can read the cookie. It is shown as **Partially supported**, never as "blocked".

Chrome support comes later, as a reduced version with its own limits list. The two are not presented as equal.

## 3. Bad Cookie Detector

Fixed rules, no machine learning. The same input always gives the same answer.

### Order of decision

The first match wins:

1. **User's rule** for this site or cookie
2. **Security guard**: things that must not be broken (below)
3. **Known cookie**: name and domain in the local database
4. **Signals**: several together, never one alone
5. **Unknown**

### Security guard

These can never be classified as tracking by signals alone:

- names that match known session, login and CSRF patterns
- first-party cookies with `HttpOnly` whose name or behaviour points to a session
- cookies set or changed right after a password form or a login redirect
- names starting with `__Host-` or `__Secure-`

The guard prevents wrong blocking. It does not prove that a cookie is harmless: a tracker can choose a login-like name. The explanation then says "kept because it looks like a login cookie", not "safe".

### Signals

| Signal | Points towards | Never enough alone because |
|---|---|---|
| Third-party context | tracking | embedded logins and payments are third-party too |
| Domain on a tracker list | tracking | lists contain mistakes |
| Domain hidden behind the site's own name (CNAME) | tracking | shops and CDNs also use CNAMEs |
| Same value seen under several websites | cross-site tracking | shared login services do this |
| Lifetime over 13 months | persistence | many harmless settings last long |
| Looks like a unique ID | identifier | **login and CSRF tokens look identical** |
| Comes back after deletion | respawning | sites normally set some cookies again |
| Copied into a URL to another company | sharing | payment references do this |

"Unique-looking" counts only together with third-party context or cross-site behaviour. High randomness alone never lowers a cookie's standing.

To notice "same value under several websites", the extension keeps a salted hash in memory. The salt is new at every browser start and is never saved.

### Confidence

| Level | Requires |
|---|---|
| High | exact match in the database, or the user's own rule |
| Medium | tracker list **and** at least one independent signal |
| Low | two or more signals, no list |
| None | "Unknown" |

These are categories, not probabilities. No percentages, because we have nothing measured to base them on.

### Example

> **`_ga`**: Analytics · confidence: high
> A known Google Analytics cookie. It recognises you on your next visit to this website. Lasts 2 years.
> The website works without it. **Action: delete when the browser closes.**

> **`sid`**: Unknown · confidence: none
> Set by this website itself, unreadable to scripts, disappears when the browser closes. It may keep you logged in.
> **Action: allow.**

## 4. Actions

| Class | Balanced | Strict |
|---|---|---|
| Essential, authentication, security | allow | allow |
| Functional, preference | allow | this session |
| Analytics | this session | block |
| Advertising, cross-site tracking | block | block |
| Suspicious | this session + show | block |
| Unknown, session only | allow | allow |
| Unknown, persistent | allow + show | **this session** |

Unknown persistent cookies become temporary in Strict instead of being blocked. The site keeps working, but the memory is gone afterwards.

**Modes:** Observe (default) → Balanced → Strict. Observe shows what *would* have happened.

**Never:** remove `Secure`, `HttpOnly` or `SameSite`, extend a lifetime, or change a value. A lifetime may only be shortened.

## 5. When a website breaks

1. A button in the toolbar: **"This page isn't working"** → allows everything for this tab for 15 minutes and reloads.
2. If it helped: "What did the page need?" shows the cookies concerned, and the user can keep an exception for this site.
3. The exception covers one website, is visible in a list and can be removed.

## 6. Selective memory

The user picks websites to **remember**. All other websites are forgotten when the browser closes.

```
[*] sites you use
[ ] everything else
```

The program does not guess which logins matter. It asks **once, when the browser has closed**:

```
You logged in to 3 sites
  [*] github.com        (remembered before)
  [*] youtube.com       (remembered before)
  [ ] some-shop.example
The rest: 214 cookies will be removed        [ Done ]
```

- Sites the user approved before are already ticked.
- **No answer** (PC switched off, window closed): nothing is decided. The question comes back before the browser opens again.
- Known trackers are removed on remembered sites too.
- "Log in with Google" and similar: if a remembered site needs a second site to stay logged in, the window says so and asks about that one as well.
- Browser in a box or in a profile started by CLUCKBOX: CLUCKBOX shows the window and cleans the closed profile **from outside**, so the browser does not check itself. The profile's files are untrusted data.
- Cookie Guardian alone: an extension cannot reliably stop the browser from closing (to be checked), so it asks at the next start.

| Set-up | How | Reliability |
|---|---|---|
| Persistent profile | Extension deletes everything not on the list at close, and again at start in case the browser crashed | Good; verified at next start |
| Disposable profile or box | The whole profile is deleted | Strongest; nothing is remembered |

Cookies are not copied from one profile to another. Browsers increasingly tie them to one profile, and a file with copied login cookies would be a gift to a thief.

## 7. Supercookie Guardian

| Method | What the browser does | What we add | Limit |
|---|---|---|---|
| localStorage, IndexedDB | Separated for third parties (both browsers) | Deleted for sites not remembered | First-party use during a visit is untouched |
| Service workers | Separated for third parties | Shown and deleted per site | Sites lose offline mode |
| Cache and ETag identifiers | Network state separated | Cache emptied at close | Within one session a site can still recognise you |
| Bounce tracking | Firefox Strict | Switch on Strict; show it | Firefox Standard only simulates it (dry run) |
| CNAME-cloaked trackers | – | Firefox extension can look up DNS names; list check | Not available in Chrome this way |
| Tracking parameters in URLs | Firefox Strict | Short list of known parameters | See rule below |
| Respawning | – | Noticed and shown | Server-side recognition is invisible to us |
| Canvas, WebGL, audio | Firefox Strict has fingerprint protection | Switch it on; no own spoofing | Reduces, does not remove |
| WebRTC address | – | Setting: only through the proxy, or off | Off breaks video calls |

**No random fingerprints.** An odd, changing fingerprint can stand out more than an ordinary one, and it breaks websites.

**URL rule:** remove only parameters on a fixed list (`fbclid`, `gclid`, `utm_*` and similar). Never touch a URL that contains `state`, `code`, `nonce`, `token`, `sig`, `signature`, `expires`, `X-Amz-*` or `hmac`, and never touch payment or login sites on the exception list. If in doubt, leave the URL alone.

## 8. Dashboard

Per website: *Works with · Remembered · Forgotten at close · Blocked · Not known*. One line of explanation for each cookie. No total score and no "you are 87 % protected".

Each protection carries the status from [ARCHITECTURE.md](ARCHITECTURE.md) §10.

## 9. Data and updates

- Database (cookie names, parameter list, CNAME list) is a data file with a source and licence for every entry.
- Updates only when the user asks, over HTTPS, SHA-256 shown, old versions kept for rollback, as in CLUCKFILTER.
- Lists can only *add* restrictions. They contain no code.
- Tracker data with non-commercial licences (Disconnect, DuckDuckGo Tracker Radar, Ghostery) is not shipped.

## 10. Order of work

1. **Inspector**: shows and explains, changes nothing. Useful from day one.
2. Session actions: forget at close, remember chosen sites.
3. Blocking in the response header (Firefox).
4. "This page isn't working" and exceptions.
5. Supercookie part.
6. Chrome version with reduced promises.
