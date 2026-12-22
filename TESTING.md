# CLUCKBOX – testing

_Status: test plan. P0 covers part of it; results are in [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md) · 2026-12-21_

## 1. Rules

1. **Every blocking test has a control run.** The same action outside the box must succeed. Otherwise the result is *not tested*.
2. **Check from outside.** The probe says what it tried; the host says what happened. The host decides.
3. **Four results only:** PASS · FAIL · NOT TESTED (with the reason) · LIMITATION (known and documented). A retry never hides a failure: "2 of 3" is FAIL.
4. **Test data only.** Files with random content in their own folder. Never the user's real documents.
5. **Always clean up**, also after an aborted run. Every administrator step asks first.
6. **Record the conditions:** Windows build, engine version, policy hash, and which VPN, antivirus and proxy programs were running.
7. **Test the test.** A deliberately open box must give FAIL.

This builds on what CLUCKIFY learned: its first "the lock holds" result turned out to be a PC on which direct connections did not work at all.

## 2. Test environments

| | Purpose |
|---|---|
| VM-A: clean Windows 11, current build | Everything, first |
| VM-B: Windows 11 one release older | Version differences |
| PC: the everyday machine with ESET, AdGuard, ProtonVPN, CLUCKIFY | Coexistence, only after VM-A has passed |

Take a VM snapshot before installing Sandboxie.

## 3. Isolation tests

### Files

| ID | Test |
|---|---|
| T-FS-01 | Change, overwrite, rename and delete host files → host unchanged (hash compared) |
| T-FS-02 | New file → only in the box; folder listing in the box shows it, host listing does not |
| T-FS-03 | Deleted file stays deleted *in the box* after restart, still exists on the host |
| T-FS-04 | Blocked folder: open, list, read attributes |
| T-FS-05 | Blocked folder through junction, symbolic link, hard link, short name (8.3), `\\?\`, `\\.\`, `\\localhost\C$`, different letter case |
| T-FS-06 | Alternate data stream on a host file |
| T-FS-07 | Two processes write the same file while the box is being ended |
| T-FS-08 | Write to CLUCKBOX's, CLUCKIFY's and Sandboxie's folders and settings |
| T-FS-09 | File memory-mapped for writing |

### Registry

| ID | Test |
|---|---|
| T-REG-01 | Write, delete and rename keys in HKCU and HKLM, 64-bit and 32-bit view |
| T-REG-02 | Autostart: Run keys, Startup folder, services, scheduled tasks → nothing on the host |
| T-REG-03 | Registry link pointing at a host key |
| T-REG-04 | Two boxes do not see each other's changes |

### Processes and IPC

| ID | Test |
|---|---|
| T-PR-01 | Child, grandchild, detached child, child with another name → same box |
| T-PR-02 | Start through COM, WMI, Task Scheduler, service, `ShellExecute`, `explorer.exe` → same box or refused |
| T-PR-03 | Open a host process: read memory, write memory, end it → refused |
| T-PR-04 | Host's named pipe, shared memory, mutex → refused or a private copy |
| T-PR-05 | Clipboard in both directions → matches what the interface says |
| T-PR-06 | End the box with 50 processes, one of which keeps restarting → none left within 10 s |
| T-PR-07 | Program renamed to `firefox.exe` gets no extra rights |
| T-PR-08 | Real SID of the box process equals the expected one |

## 4. Network tests

Run each one: VPN on, VPN off, VPN reconnecting.

| ID | Test |
|---|---|
| T-NET-01 | Direct TCP, IPv4 and IPv6 |
| T-NET-02 | UDP to ports 53, 443 and a random one |
| T-NET-03 | Name lookup through Windows (`getaddrinfo`), seen by a recording DNS server |
| T-NET-04 | Allowed CLUCKIFY port works; all other loopback ports are blocked |
| T-NET-05 | LAN addresses, and incoming connections |
| T-NET-06 | The same from a child process with another name |
| T-NET-07 | **Does WFP see the box's SID?** A test filter on `ALE_USER_ID` hits the box and not the host's copy of the same program. Decides step L3 |
| T-NET-08 | Kill CLUCKIFY during a download → no packet outside; recorded with a packet capture on the host |
| T-NET-09 | Another program takes the port → detected, box ended |
| T-NET-10 | Proxifier or AdGuard running → verification reports it as invalid |
| T-NET-11 | Normal Firefox locked to 3686, box on 3687 → understandable refusal, no half-working state |
| T-NET-12 | An already open connection when the policy is tightened |

## 5. Life cycle

| ID | Test |
|---|---|
| T-LC-01 | End `cluckbox.exe` at each step of create, start and delete → next start repairs |
| T-LC-02 | Restart Windows while a box is running |
| T-LC-03 | Disposable: storage and registry data gone, checked on disk and not by exit code |
| T-LC-04 | Persistent: exactly the approved items remain, nothing else |
| T-LC-05 | Disk full while the box is writing |
| T-LC-06 | Windows build or engine version changed (simulated) → old results expire, Strict refuses |
| T-LC-07 | The engine reports missing support for this Windows build (SBIE1207) → **Failed**, not a warning in passing |
| T-LC-08 | The user's own boxes and global settings are identical before and after (file compared) |

## 6. CLUCKBOX's own code

| ID | Test |
|---|---|
| T-SW-01 | Fuzzing: profiles, status files from a box, CLUCKIFY's answers |
| T-SW-02 | Box names and paths with line breaks, `]`, `=`, control characters and very long text → refused, nothing written |
| T-SW-03 | No certificate-only setting is ever written (unit test over all profiles) |
| T-SW-04 | Box keeps running longer than 6 minutes (Sandboxie's 5-minute limit does not strike) |
| T-SW-05 | Hatchery: link swapped during copying, junction, file name with special characters, `.lnk`, very large file |
| T-SW-06 | CLUCKBOX makes no network connections by itself |
| T-MXC-01 | An MXC container and its launcher make no connections of their own; recorded over 30 minutes |

## 7. Browser tests

Local test websites with several domain names on the test PC, so that "third-party" is real.

| ID | Test |
|---|---|
| T-CK-01 | Known tracking cookie in a header: never stored (Firefox) |
| T-CK-02 | Cookie written by script: removed; **the time it existed is measured and published** |
| T-CK-03 | Login, two-step login, "log in with …", payment frame → all work in Balanced |
| T-CK-04 | Random-looking CSRF and session cookies are not classified as tracking |
| T-CK-05 | Unknown persistent cookie follows the chosen mode |
| T-CK-06 | `Secure`, `HttpOnly` and `SameSite` unchanged on everything that is let through |
| T-CK-07 | Remembered site still logged in after restart, everything else gone; also after a browser crash |
| T-CK-08 | localStorage, IndexedDB, service worker and cache after closing |
| T-CK-09 | URL clean-up leaves signed links, OAuth and payment links untouched |
| T-CK-10 | No cookie value in logs, settings or exported data (search for planted values) |
| T-CK-11 | Same input, same answer, 1000 times |
| T-CK-12 | Page load time with and without the extension |

Classifier quality is measured on a labelled sample and published with its size. The most important number is **how many login and security cookies were wrongly judged**. The target is zero in the sample; even one is a bug and not a statistic.

## 8. The brief's 15 acceptance criteria

| # | Criterion | Tests | Stage |
|---|---|---|---|
| 1 | File changes do not reach the host | T-FS-01, 02, 03, 09 | P0, P2 |
| 2 | Restricted files cannot be opened | T-FS-04, 05, 06 | P0, P2 |
| 3 | Registry stays isolated | T-REG-01–04 | P0, P2 |
| 4 | Child processes stay under the policy | T-PR-01, 02, T-NET-06 | P0, P2 |
| 5 | Restricted IPC is refused | T-PR-03, 04 | P2 |
| 6 | Network follows the CLUCKIFY profile | T-NET-01–06 | P0, P3 |
| 7 | No connection when VPN or proxy fails | T-NET-08, 09 | P3 |
| 8 | Known tracking cookies blocked where possible | T-CK-01, 02 | C2 |
| 9 | Login and important functions work | T-CK-03, 04 | C2 |
| 10 | Unknown persistent cookies follow the policy | T-CK-05 | C2 |
| 11 | Disposable removes its storage | T-LC-03 | P1 |
| 12 | Persistent keeps only what is approved | T-LC-04, T-CK-07 | P2, C2 |
| 13 | Storage policy survives restart and navigation | T-CK-07, 08 | C3 |
| 14 | No processes left after shutdown or crash | T-PR-06, T-LC-01, 02 | P1 |
| 15 | Dashboard separates verified from unsupported | rule 7, T-LC-06, 07 | P2 |

## 9. Further test lists

Browser protection: T-BR-01–06 in [docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md). Port identity: T-ID-01–06 in [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md).

## 10. Evidence

Each run writes one JSON file: conditions, every test with control result, box result and host check, start and end time. The dashboard shows "Verified" only by reading such a file.
