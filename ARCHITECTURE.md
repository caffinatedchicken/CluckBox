# CLUCKBOX – architecture

_Status: proposal, no code · 2026-12-21 · evidence in [RESEARCH.md](RESEARCH.md)_

> CLUCKBOX controls what applications can touch.
> CLUCKIFY controls where applications can connect.
> CLUCKNS controls how applications resolve the world.

## 1. The central idea

CLUCKBOX does not build a sandbox engine. It is a **policy manager and verifier** on top of engines that already exist:

1. turn a readable profile into the engine's settings;
2. start, watch and end programs;
3. **run test probes inside the box and report what was actually blocked.**

Step 3 is what CLUCKBOX adds. An engine reports that a setting is on. CLUCKBOX reports whether it worked, on this PC, with this Windows build.

## 2. Overview

```
 cluckbox.exe (GUI + CLI, normal user, Go + native Win32)
   ├─ profiles      readable JSON → validated policy
   ├─ lifecycle     create · start · list · end · delete · crash recovery
   ├─ audit         runs probes, stores evidence, sets status
   ├─ hatchery      approved files out of the box
   └─ backend interface
        ├─ sandboxie    official install, unmodified      ← first
        ├─ mxc          own telemetry-free build          ← experiment
        ├─ winsandbox   Windows Sandbox (.wsb), VM level  ← later
        └─ profile      separate browser profile only; NOT isolation
 cluckprobe.exe  small test program that runs inside a box and tries forbidden things
 Cookie Guardian browser extension (Firefox first); works without CLUCKBOX
 CLUCKIFY        optional: proxy port, VPN binding, filtering, WFP
```

**CLUCKBOX has no privileged component of its own.** The privileged parts belong to Sandboxie, Windows, or CLUCKIFY's existing service. If a feature seems to need a CLUCKBOX service, it first needs its own threat model and the owner's approval.

## 3. The brief's components, and where they live

Nine names do not mean nine programs. Most are packages inside one executable.

| Name in the brief | What it is here |
|---|---|
| CLUCKBOX Core | `internal/core`: profiles and lifecycle |
| CLUCKFS | `internal/policy/fs`: file policy, translated to the backend. **Not a file-system driver** |
| CLUCKREG | `internal/policy/reg`: registry policy, translated the same way |
| CLUCKPROCESS | `internal/policy/proc`: child processes, IPC, limits |
| CLUCKNET | `internal/policy/net`: per-box network rules; hands over to CLUCKIFY when linked |
| CLUCKAUDIT | `internal/audit` and `cluckprobe.exe` |
| CLUCKLINK | `internal/link`: talks to CLUCKIFY |
| Cookie Guardian, Supercookie Guardian | One browser extension, two modules |

## 4. Backend interface

```go
type Backend interface {
    Detect() (Info, error)               // installed? version? Windows build supported?
    Capabilities() CapabilitySet         // what it can enforce, per item
    Apply(Policy) (Applied, error)       // returns what was REALLY applied
    Start(BoxID, Command) (Proc, error)
    Processes(BoxID) ([]Proc, error)     // identity from the engine, never from a file name
    Terminate(BoxID) error               // success only once the process list is empty
    Delete(BoxID) error                  // success only once the storage is gone
}
```

Rules:

- **No silent downgrade.** If a profile requires something the backend cannot do, `Apply` fails and names it. The user can choose a weaker profile; CLUCKBOX never chooses it for them.
- `Applied` lists every requested item as *applied*, *partial* or *unsupported*. The interface shows that list.
- An exit code is never proof. `Terminate` and `Delete` check the result.

### Capabilities

| | sandboxie (free) | mxc | winsandbox | profile |
|---|---|---|---|---|
| Runs most Win32 programs | yes | **to test** | yes, installed each time | browser only |
| Redirects writes | yes | no: denied instead | yes, separate Windows | no |
| Hides host files by default | **no**: deny-list | mostly: deny by default, with Windows' baseline exceptions | yes | no |
| Registry isolation | yes | AppContainer rules, **to test** | yes | no |
| Children contained | yes | yes | yes | no |
| Per-box network rules | yes, kernel | yes, kernel | on or off | no |
| Proxy-only network | yes, **to test** | yes, **to test** | to be designed | no |
| Persistent state | yes | only in allowed folders | no | yes |
| Windows Home | yes | yes, with a recent Windows 11 | **no** | yes |
| Installs a driver | **yes, Sandboxie's** | no | Windows feature | no |

## 5. Box types

| Type | Files | Storage at the end | Network | Backend |
|---|---|---|---|---|
| Standard | writes redirected | kept | normal | sandboxie |
| Privacy | Standard + personal folders blocked | kept | normal or CLUCKIFY | sandboxie |
| Disposable | as Privacy | **deleted** | normal or CLUCKIFY | sandboxie |
| Persistent | as Privacy | only approved items kept | normal or CLUCKIFY | sandboxie |
| Offline | as Privacy | kept | **everything blocked** | sandboxie or mxc |
| Strict | Privacy + verification required before every start | deleted | CLUCKIFY port only, or none | sandboxie, later winsandbox |
| Custom | user's choice | user's choice | user's choice | any |

"Strict" on Sandboxie means *verified and narrow*. It is not suitable for known malware. For that the interface points to Windows Sandbox.

### Personal folders blocked by default

Documents, Pictures, Desktop, Downloads, Videos, Music, OneDrive, `.ssh`, `.gnupg`, password-manager data, **other browsers' profiles**, CLUCKIFY's and CLUCKBOX's own folders. The user can add more.

The interface wording is fixed: **"These folders are blocked. Other files may be readable."**

## 6. Sandboxie backend

**Rules**

1. The user installs official Sandboxie. CLUCKBOX detects it, checks its signature and version, and links to the download.
2. CLUCKBOX only touches boxes whose name starts with `Cluck_`. Existing boxes and global settings stay untouched, with one exception: `NetworkEnableWFP`, which is global. It is changed only after the user agrees, and the old value is recorded.
3. CLUCKBOX never writes settings that need a certificate: `UsePrivacyMode`, `UseRuleSpecificity`, `UseSecurityMode`, `SysCallLockDown`, `RestrictDevices`, `ConfidentialBox`, `ProtectHostImages`, `NoSecurityIsolation`, `UseFileImage`, `UseRamDisk`, `NetworkUseProxy`, `NetworkDnsFilter`. A unit test enforces the list. If the user has a certificate, a later version may offer them as an extra.
4. Settings that open holes (`OpenFilePath`, `OpenPipePath`, `OpenIpcPath`, `Breakout*`, `UnfilteredToken`, `OriginalToken`) are not generated from profiles in version 1.

**Example: Disposable box locked to a CLUCKIFY port [to test]**

```ini
[GlobalSettings]
NetworkEnableWFP=y

[Cluck_browser1]
Enabled=y
SandboxieLogon=y
BlockNetworkFiles=y
ClosedFilePath=%Personal%
ClosedFilePath=%UserProfile%\.ssh
NetworkAccess=*,Block
NetworkAccess=*,Allow;Address=127.0.0.1;Port=3687;Protocol=TCP
ClosedIpcPath=\RPC Control\DNSResolver
```

Per Sandboxie's documentation, a rule with both address and port outranks one with neither. Without any matching rule, traffic is *allowed*, which is why the broad block is required. The last line closes the DNS path through the Windows DNS service; it will break programs that do not send names to the proxy.

**Before each start**

```
Sandboxie present, signed, minimum version? → no → refuse
Windows build or Sandboxie version changed since last verification?
    → Strict: verify now, refuse on failure
    → others: warn, status falls back to "Enabled but unverified"
Start → read back box name and SID of the first process → mismatch → end the box
```

The version check matters because Sandboxie switches isolation *off* on Windows builds it does not know.

## 7. MXC backend (experiment)

- Built from a pinned commit with telemetry removed (`MXC_TELEMETRY_COMPONENT_PATH` empty). **Microsoft's published packages are not used.**
- First use: command-line tools and downloaded utilities that need no write redirection.
- Gate: T-MXC-01 (no connections of its own) and the common probe suite.

## 8. Storage, persistence and Hatchery

```
%LocalAppData%\CLUCKBOX\
  profiles\*.json     settings, atomic writes
  state\journal.json  boxes, last action, delete-pending
  evidence\*.json     probe results, no personal content
```

- **Journal first.** "Delete pending" is written before deletion starts. After a crash, the next start finishes the job. This is the pattern CLUCKIFY already uses.
- **Selective persistence** means *delete everything except a list*. The list names folders or browser items. Anything not listed goes.
- **Deletion wording:** "The box's storage was removed." Never "erased" or "no traces". Windows' own records, backups and SSD remnants are out of reach.

**Hatchery** is the only way out of a box:

1. The user picks files. No automatic rules in version 1.
2. CLUCKBOX opens the file *from outside*, refuses links and junctions, and checks that the final path is still inside the box.
3. The file is copied to a Hatchery folder outside the box, and marked as coming from the internet so that SmartScreen and Office's protected view react.
4. Name, size, type and SHA-256 are shown before the user moves it on. CLUCKBOX never opens it.

## 9. Trust between components

| Channel | Direction | Rule |
|---|---|---|
| Box → CLUCKBOX (probe results, extension status) | one way, file inside the box, read from outside | **Untrusted.** Size limit, strict schema, never a path or a command |
| CLUCKBOX → box | command line and settings only | No secrets |
| CLUCKBOX ↔ CLUCKIFY | named pipe | see [CLUCKIFY_INTEGRATION.md](CLUCKIFY_INTEGRATION.md) |
| Extension ↔ native program | **not used across the box boundary** | see below |

A native-messaging helper is started by the browser. In a boxed browser the helper is therefore boxed as well. Letting it talk to the host would mean opening a pipe through the box wall, exactly the kind of hole CLUCKBOX exists to avoid. The extension writes a small status file instead, and CLUCKBOX reads it as untrusted data.

A program in the box can also *fake* probe results. Verification therefore only counts when `cluckprobe.exe` runs in a fresh box with the same policy and no other program, and wherever possible the result is confirmed from the host side.

## 10. Status model

| Status | Requires |
|---|---|
| Verified | A probe tested this on this Windows build, engine version and policy, **and** the control run succeeded |
| Enabled but unverified | Setting read back from the engine; no valid probe |
| Partially supported | Some of it is enforced; the missing part is named |
| Unsupported | The backend cannot do it |
| Failed | A probe got through, or a check could not finish |

A result expires when the Windows build, engine version, policy or running network software changes. **Green is used for Verified only**, always together with text or a symbol.

## 11. Technology

| Choice | Why |
|---|---|
| Go + native Win32 | Same as CLUCKIFY: one small file, no runtime, shared packages (`i18n`, `notify`, audit wording) |
| Few dependencies | Same supply-chain rule as CLUCKIFY |
| Extension in plain JavaScript | No build step, easy to read and review |
| JSON profiles | Readable, testable, can be shared |

Resource targets, to be measured and not yet achieved: GUI under 30 MB RAM when idle, nothing left running when no box is active and the window is closed, no polling faster than once per second.

## 12. Alone or together

Each BAWK program works alone. They are designed to be run together:

```
[ PC [ CLUCKBOX: browser + Cookie Guardian ] ] -> [ CLUCKIFY ] -> internet
```

| Layer | Takes care of |
|---|---|
| Cookie Guardian, in the browser | trackers while you browse |
| CLUCKBOX, around it | what a program can touch; cleaning up afterwards |
| CLUCKIFY, at the door | where connections may go; lists of harmful sites |

No layer relies on another one having done its job. A missing layer is shown as missing.

## 13. Decisions

| # | Decision | Alternative | Why |
|---|---|---|---|
| BX-1 | No own kernel driver | Custom minifilter | Signing, and the risk of kernel bugs |
| BX-2 | Control official Sandboxie; no fork | Fork the GPLv3 core | A rebuilt driver would need Microsoft's signature |
| BX-3 | Everything must work without a certificate | Require one | No subscriptions; free for everyone |
| BX-4 | Verify with probes and a control run | Trust the settings | "Security claims must be supported by actual verification" |
| BX-5 | No CLUCKBOX service | Own service | Smaller attack surface; nothing in the plan needs one |
| BX-6 | MXC only as a telemetry-free build | Microsoft's packages | BAWK rule: no telemetry |
| BX-7 | Extension does not depend on the sandbox | One combined product | Useful without a driver, and testable separately |
| BX-8 | No native messaging across the box | Open a pipe | It would weaken the box |
| BX-9 | Firefox first | Chrome first | Only Firefox lets a normal extension act before a cookie is stored |
| BX-10 | Browsers get their own profile by default, not a Sandboxie box | Box by default | Sandboxie replaces parts of the browser's own sandbox, and the browser's self-report is then unreliable ([docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md)). To be measured in P0b |
| BX-11 | "Locked to CLUCKIFY: verified" needs the authenticated gateway (BX-12) or a reserved port | Owner check only | An owner check always leaves a gap ([docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md)) |
| BX-12 | Chained proxy: box → CLUCKBOX gateway → CLUCKIFY | Box straight to CLUCKIFY's port | CLUCKBOX holds the port for as long as the box lives, and knows which box is calling |
| BX-13 | Forget everything except sites the user ticked; ask once after closing | Guess which cookies are needed | Login and tracking cookies look alike |
