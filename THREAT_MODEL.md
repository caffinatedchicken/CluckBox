# CLUCKBOX – threat model

_Status: planning, nothing implemented · 2026-12-21_

## 1. What we protect

1. Personal files on the host: from being changed, and as far as the backend allows, from being read.
2. Windows itself: autostart, system settings, installed programs.
3. Credentials and logged-in sessions, above all the normal browser's profile.
4. The real IP address and the DNS lookups, when the user has chosen a CLUCKIFY profile.
5. Browsing: not being recognised across websites.
6. Honest status: the user can rely on what the dashboard says.

## 2. Trust

| Trusted | Not trusted |
|---|---|
| Windows kernel, drivers and firmware | Every program in a box |
| Sandboxie's driver and service (official, minimum version) | Every website and its scripts |
| CLUCKBOX outside the box | Every file that comes out of a box |
| CLUCKIFY's service, when linked | Everything a boxed program reports about itself |
| The user's own choices | Downloaded filter lists: data, never code |

## 3. Security levels

Which kind of program belongs where. The interface says the same thing in short form.

| Situation | Sandboxie box | Windows Sandbox / VM |
|---|---|---|
| Messy but honest program (installers, tools, games) | **Good fit** | Works, more effort |
| Privacy and tracking, throw-away browsing | **Good fit** with a browser profile and Cookie Guardian | Possible |
| Greedy program that reads what it can | Partly: only listed folders are blocked | **Better** |
| Unknown program that may be malicious | Reduces damage; **not a promise** | **Use this** |
| Known malware | **No** | Only in a dedicated VM, offline |
| Program that asks for administrator rights | Runs with the rights the box gives it; more ways to attack the engine | **Use this** |
| Malicious driver, or an attacker who is already administrator | **No protection** | A VM protects the host from the *guest's* administrator, not from the host's own |

## 4. Threats

Status: **D** designed · **T** needs a Windows test before it may be claimed · **X** accepted, not solved.

### Leaving the box

| # | Threat | Response | Status |
|---|---|---|---|
| B1 | Bug in the sandbox engine allows an escape. This has happened: several were fixed in October 2026 | Minimum version enforced; version shown; no "malware-proof" wording; Windows Sandbox recommended for unknown programs | X |
| B2 | Windows update makes the engine switch isolation off | Verification expires with the Windows build; Strict refuses to start | D, T |
| B3 | Links, junctions, hard links, alternate data streams or network paths used to reach host files | Engine's responsibility; probed in every verification | T |
| B4 | A child process, scheduled task, service, COM server or WMI starts a program *outside* the box | Engine's responsibility; one probe per route | T |
| B5 | Attack through shared memory, pipes or window messages | Engine defaults kept; no "open" rules generated from profiles | T |
| B6 | Boxed program changes CLUCKBOX's or the engine's settings | Those folders are blocked in every box; probe tries to write there | D, T |
| B7 | Clipboard used to read or plant data | Shown honestly per backend; free Sandboxie's control not yet researched | T |

### Reading without permission

| # | Threat | Response | Status |
|---|---|---|---|
| R1 | Program reads personal files. The free engine **allows reads by default** | Personal folders blocked; fixed wording that other files may be readable | D, partly X |
| R2 | Program steals cookies from the normal browser | Other browsers' profiles always blocked | D, T |
| R3 | Program identifies the PC by hardware, user name or installed software | Not solved by process isolation; stated | X |
| R4 | Camera, microphone, screen | Not claimed until researched and tested | X |

### Network

| # | Threat | Response | Status |
|---|---|---|---|
| N1 | Direct connection past the chosen CLUCKIFY port | Kernel rule: block everything, allow one address and port | T |
| N2 | DNS through the Windows DNS service, outside the box's rules | Close that path in proxy-only boxes; names resolved through the proxy | T |
| N3 | UDP, QUIC, WebRTC or IPv6 as a side road | Covered by the same block; probed separately, IPv4 and IPv6 | T |
| N4 | CLUCKIFY or the VPN stops | The only allowed port is closed, so there is no route. Never a fallback | D, T |
| N5 | Another program takes over CLUCKIFY's port while CLUCKIFY is stopped | Check who owns the port before start and while the box runs; port reservation in CLUCKIFY closes the remaining gap | D, T |
| N6 | Program uses a *different* CLUCKIFY port with looser rules | Only one port allowed | T |
| N7 | Another network driver (Proxifier, AdGuard, download managers) takes the connection first. Measured by CLUCKIFY with Proxifier | Detect and warn; verification is invalid while it runs | T |
| N8 | VPN's own rules open loopback. Measured by CLUCKIFY with ProtonVPN | Test with the VPN on and off | T |
| N9 | Another boxed program relays traffic for this one | Boxes keep separate rules; loopback between boxes probed | T |

### CLUCKBOX itself

| # | Threat | Response | Status |
|---|---|---|---|
| C1 | Boxed program feeds CLUCKBOX a harmful status file | Read as untrusted: size limit, strict format, no paths or commands | D |
| C2 | Boxed program fakes "all tests passed" | Verification runs in a fresh box containing only the probe, and is confirmed from the host | D |
| C3 | Harmful file leaves through Hatchery | Explicit approval, link checks, internet mark, never opened by CLUCKBOX | D |
| C4 | File swapped between check and copy | Open once, check the opened file, copy from that same handle | D, T |
| C5 | Shared profile weakens security | Imported profiles show every loosened setting; "open" rules are rejected | D |
| C6 | Box name or path injects lines into `Sandboxie.ini` | Strict character set, line breaks refused, fuzz tested. Sandboxie itself had a bug of this type | D, T |
| C7 | Crash leaves programs running or storage undeleted | Journal, clean-up at next start, reported to the user | D, T |
| C8 | Installing Sandboxie adds a driver and a SYSTEM service to the PC | Said before installation; the user decides; removal instructions included | X |
| C9 | Tampered download of CLUCKBOX or the engine | Signature and hash checks; signed CLUCKBOX releases before any public release | D |

### Browser

| # | Threat | Response | Status |
|---|---|---|---|
| W1 | Tracking cookies, storage and recreated cookies | [PRIVACY_ENGINE.md](PRIVACY_ENGINE.md) | T |
| W2 | Fingerprinting | Browser's own protection only; no random fake values | partly X |
| W3 | The extension itself becomes a risk: it can see all web traffic | Little code, no remote code, no network requests except list updates the user starts, no cookie values stored | D |
| W4 | Wrongly blocked login or payment | Observe mode first, per-site exceptions, one-click undo | D, T |
| W5 | Boxed browser loses part of its *own* sandbox, because Sandboxie replaces some of its tokens and clears some process protections; the browser may still report them as active | Own profile without Sandboxie is the default (BX-10); measured from outside in P0b | T |
| W6 | Hostile filter list blocks security sites or weakens rules | Lists can only block, never allow; hash, previous versions, rollback, as in CLUCKFILTER | D |

## 5. Not covered

- Attackers who already control Windows or have administrator rights
- Malicious drivers, firmware and hardware
- Traces outside the box: Prefetch, page file, hibernation file, event logs, backups, SSD remnants
- Being recognised by how one writes, logs in or behaves
- Anonymity against someone who can observe the whole network
- Cookies in programs other than a supported browser

## 6. Words we do not use

"Bulletproof", "100 %", "malware-proof", "untraceable", "anonymous", "military-grade". And "Verified" never appears without a stored test result behind it.
