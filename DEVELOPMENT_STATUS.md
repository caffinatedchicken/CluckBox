# Development status

## 2026-12-22 – Cookie Guardian 0.3.0

Firefox extension, independent of the rest. Shows and explains cookies, removes everything except ticked sites when the user presses the button, and has a graveyard.

| Tested | Where | Result |
|---|---|---|
| Rules (23 tests) | Node 22 | pass |
| Whole extension, local test sites, separated third-party cookie | Firefox 162, Linux, automatic | pass |
| Mozilla's `web-ext lint` | | 0 errors, 1 warning (Android only) |
| 0.1.0 by the owner: Firefox in Windows Sandbox, real websites | Windows 11 | 52 cookies seen, 51 removed, 0 left. **No headstones:** the list of trackers was too short |
| 0.1.1 by the owner, same place | Windows 11 | 47 seen, 47 removed, headstones for Braze, Amplitude, Mixpanel and more. **Found:** full cookie names held customer numbers that can identify the site. Fixed in 0.1.2 |
| 0.1.1 again, everyday sites (GitHub, Google, IMDb, Apple, Sony, Deezer) | Windows 11 | 97 buried in total, all gone; 86 had no headstone of their own. **Found:** Cloudflare's security cookies got tracker headstones, GitHub said "login?" to a visitor, and logins were counted as unknown. Fixed in 0.2.0 |
| 0.2.0 by the owner, no box on | Windows 11 | "Said no 285 times, cut 5 calls". Cookie banner answered with "all": on Ekstra Bladet it came back once, but not in a new tab. Only 5 calls cut: the list of tracker domains is short |
| 0.3.0 (empties drawers) on real websites, containers | – | **not run** |

0.1.1 recognises names from the Open Cookie Database, counts the rest as unknown, and no longer calls a plain session "login?".

The no box is new in 0.2.0, off by default. In the test an unticked site got no cookies back, a tracker was never called, and a ticked site kept its login but not its `_ga`.

0.3.0 also empties localStorage, sessionStorage, IndexedDB and service workers of sites without a tick. The test checks localStorage: emptied for the shop, kept for the ticked site. The others are handed to Firefox and not checked.

Not in it yet: "keep this login?" when the browser closes, the cache. It is not signed, so Firefox only loads it temporarily.

## 2026-12-21 – prototype P0 (0.0.1-p0)

**First results from real Windows: nothing got through.** On Windows Server 2025, and on Windows 11 inside Windows Sandbox.

| | |
|---|---|
| Built | `cluckprobe.exe` (28 checks), `cluckbox.exe` (`status`, `verify`, `cleanup`) |
| Backend | Sandboxie only. MXC and Windows Sandbox are not in the program |
| Works without a certificate | yes: the run below had none; a test checks the list of permitted settings |

### Tested, and what that is worth

| What | Where | Result |
|---|---|---|
| Our own code, race detector, short fuzzing | Linux | pass |
| Whole sequence with a **stand-in** for Sandboxie | Wine 9 and Windows Server 2025 | pass |
| Control run | Windows Server 2025 (10.0.26100.34034), administrator | every action tried works outside a box |
| **Self-test** (deliberately open box) | the same, Sandboxie Classic 5.74.2 | OK: the open holes were reported as FAIL |
| **Real test**, 3 runs in a row | the same | **28 PASS, 0 FAIL, 0 NOT TESTED** each time → VERIFIED for that machine and those settings |
| Control run | Windows 11 (10.0.26100.10251) in Windows Sandbox, administrator, 2026-12-22, by the owner | 24 of 28 actions work outside a box. The other four: short names are off on that drive, DNS not requested, two need a box |
| **Self-test** | the same Windows 11 sandbox, Sandboxie Classic 5.74.2 | OK: the open holes were reported as FAIL |
| **Real test**, 3 runs in a row | the same | **27 PASS, 0 FAIL, 1 NOT TESTED** each time (short file names are off on that drive) → INCOMPLETE |
| Windows 11 on a real PC or a full VM | – | **not run** |
| VPN, ESET, normal user | – | **not run** |

Source: GitHub Actions run 50916004422 (commit 5c48e65); the evidence files are attached there. The run before it (50915129738) gave 27 PASS and 1 NOT TESTED: that account had no autostart key in its registry. The test now creates the key and removes it again.

These results are for that machine and those settings. P0 does not cover COM, WMI, services, pipes, clipboard, devices, browsers or a failing VPN (see docs/P0_TEST.md).

### Bugs found by the stand-in tests, fixed

- If a program left the box *and* the probe's answer was missing, the verifier did not recognise its own stray process, and clean-up got stuck. The host now finds its processes itself.
- Clean-up trusted `schtasks`' exit code. It now also looks for the task's name.
- Evidence files could contain the user name and the PC's address through Windows' error messages. Now replaced.

### Learned on Windows 11

Windows Sandbox refused to start the unsigned programs ("blocked by your organization's Device Guard policy"). They ran after `VerifiedAndReputablePolicyState` was set to 0 and the policy refreshed **inside the sandbox**, which points to Smart App Control. Users with Smart App Control on will meet the same wall: **releases must be signed before others can use them.**

Sandboxie Classic, driver included, installs and runs inside Windows Sandbox. That makes it a quick, throw-away test environment. Sandboxie shows `SBIE2205 … schtasks.exe` during the test: that is the blocked way out through Task Scheduler, not a fault.

### Assumptions, checked

- Closing `\RPC Control\DNSResolver` stops name lookups through Windows: **yes, here**.
- A new hard link does not get around a blocked folder: **held here**.
- The identity check works as administrator: **yes**. As a normal user: not tried.
- Defender did not react on the test machine. ESET: not tried.

### Next

1. ~~The self-test and real test with Sandboxie on Windows 11~~: done on 2026-12-22, in Windows Sandbox. The owner's screenshots are the source; the evidence files stay in that sandbox and disappear with it.
2. As a normal user, and with a VPN.
3. Then P0b (browser measurement) or P1.

### Investigated

- Browser protection inside a box: [docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md) → BX-10
- Port identity: [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md) → BX-11
- MXC: still an experiment. The proxy inside an MXC container can be bound to a *named* peer, which solves the port question there, but `Cluckify.exe` would need a package or AppContainer identity. A telemetry-free build has not been made.
