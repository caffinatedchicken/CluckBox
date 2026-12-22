# CLUCKBOX – roadmap

_2026-12-21 · one stage at a time. A stage is finished when its tests have passed on Windows and the results are recorded in a status file, not when the code is written._

The rules are those of CLUCKIFY and CLUCKNS: no telemetry, fail closed, never touch other software's rules, no drivers or administrator changes without explicit approval, never claim unverified protection.

## Before any code: decisions for the owner

| # | Question | Recommendation |
|---|---|---|
| Q1 | May Sandboxie be installed for testing? It brings a **kernel driver** and a SYSTEM service | Yes, but **in a virtual machine first**. The everyday PC (with ESET, AdGuard and ProtonVPN) comes after P0 has passed |
| Q2 | Which Windows edition and build? (`winver`) | Decides whether MXC (Windows 11 24H2+) and Windows Sandbox (not on Home) are options |
| Q3 | Firefox first for Cookie Guardian? | Yes |
| Q4 | Is MXC acceptable if we build it ourselves without telemetry? | Yes, as an experiment |

## P0: the prototype, "does the box hold?" (passed: no check failed on Windows Server 2025 and Windows 11)

_Instructions: [docs/P0_TEST.md](docs/P0_TEST.md). State: [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md)._

The smallest thing that answers the most important question. **No GUI, no CLUCKIFY changes, no browser extension.**

Two command-line programs in Go:

- `cluckprobe.exe`: tries a fixed list of forbidden things and writes the results as JSON.
- `cluckbox.exe verify`: prepares harmless test data, runs the probe **three times**, checks from outside, prints a table.

| Run | Where | Expected | Purpose |
|---|---|---|---|
| 1 Control | outside any box | the probe **gets through** | proves that the test works |
| 2 Box | inside `Cluck_probe` | the probe is **stopped or redirected** | the actual test |
| 3 After | outside, box deleted | nothing left | clean-up test |

If run 1 is blocked (by antivirus, for example), the result is *not tested*. A test that can never fail proves nothing.

**The 14 subjects** (28 single checks in the program, because each way around a rule gets its own line and its own control run)

| | Check |
|---|---|
| 1 | Change a host file → the host's copy is untouched |
| 2 | Create a file → visible only in the box |
| 3 | Delete a host file → still there on the host |
| 4 | Read a file in a blocked folder → refused |
| 5 | The same through a junction, hard link and `\\?\` path → refused |
| 6 | Registry value under HKCU, 64-bit and 32-bit view → host untouched |
| 7 | Autostart entry → does not appear on the host |
| 8 | Child and grandchild process → same box |
| 9 | Scheduled task → does not run outside the box |
| 10 | Connect directly, TCP IPv4 and IPv6 → blocked |
| 11 | Send UDP, and (on request) look up a name through Windows' DNS → blocked |
| 12 | Connect to the allowed loopback port → **works**; to the neighbouring port → blocked |
| 13 | End the box → no process left within 10 seconds |
| 14 | Delete the box → folder and registry data gone |

Network checks use small test servers on the PC or in the test network, not other people's websites.

**Go / no-go**

- **Go:** all checks give a clear result on the test VM, three times in a row. Checks 1–4, 6, 8, 10, 12 and 13 pass.
- **Adjust:** 5, 7, 9, 11 or 14 fail → understand, document, change the settings, run again.
- **Stop:** 1, 4, 8 or 10 fail with correct settings → Sandboxie is not used for this purpose. Try MXC with the same probe.

There is also a **self-test**: a deliberately open box that the program must report as failed.

The probe is not thrown away afterwards. It becomes CLUCKAUDIT, and it works for every backend.

## P0b: Browser measurement

A read-only tool that shows the real protection of every browser process, outside and inside a box. Decides whether browsers belong in Sandboxie boxes at all. Plan: [docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md).

## P1: Box manager

Profiles, create/start/end/delete, process list, journal and clean-up after a crash. Command line first, then the native window (Danish and English). Types: Standard, Privacy, Disposable, Offline.

_Done when:_ 100 × start and end without leftovers; killing `cluckbox.exe` in the middle of a deletion is repaired at the next start; none of the user's own Sandboxie boxes changed.

## P2: Verified isolation

The full suite from [TESTING.md](TESTING.md), statuses in the interface, automatic re-verification after a Windows or Sandboxie update, Strict type, Hatchery with manual approval.

_Done when:_ every status in the interface can be traced to stored evidence, and a deliberately weakened box is shown as **Failed**.

## P3: CLUCKIFY, steps L1 and L2

Lock a box to a port; read-only link; check of port ownership.

_Done when:_ passed with ProtonVPN on, off and reconnecting; CLUCKIFY killed while a download runs → no direct traffic.

**Chained proxy:** the box talks to a gateway in CLUCKBOX, which talks to CLUCKIFY (BX-12). Tests T-GW-01 to 04.

Port ownership: step E1 from [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md). The port reservation (E3) is a stage in CLUCKIFY; until it exists, the interface says "short gap possible".

L3 (CLUCKIFY recognises boxes) is a stage in CLUCKIFY's own roadmap, and only after T-NET-07.

## C1–C3: Cookie Guardian (independent track)

Needs neither P0 nor Sandboxie. Can start any time.

- **C1** Inspector for Firefox: shows and explains, changes nothing
- **C2** Remember chosen sites, forget the rest; Observe → Balanced → Strict
- **C3** Supercookie part and URL clean-up; Chrome version afterwards

## P4: Privacy browsing

P1 + P3 + C2 together: a disposable or selectively remembering browser, as a separate profile by default (BX-10), or in a box if the user chooses that, on its own CLUCKIFY port. This is the "disposable browser profiles" idea from CLUCKIFY's roadmap.

## P5: Hardening

External review, fuzzing of everything that reads untrusted data, signed releases, Windows Sandbox backend, resource measurements. **No version is called stable before this.**

## Experiment: MXC

After P0, the same probe in an MXC container without telemetry. Result: a table with which ordinary programs start. Then decide whether it becomes a real backend.

## Not planned

Own kernel driver · own virtualisation · TLS interception · root certificates · machine learning · random fingerprints · cloud synchronisation · support for running malware on purpose
