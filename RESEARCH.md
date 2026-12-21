# CLUCKBOX – research

_Status: research, no code · 2026-12-21_

How each statement is backed:

- **[source]** read in source code or official documentation on 2026-12-21; reference in §9
- **[owner-tested]** measured on Windows earlier and recorded in CLUCKIFY's or CLUCKNS's status files
- **[assumption]** expected, not tested
- **[to test]** needs a Windows test before anything is built on it

No Windows machine was used for this research. **Nothing here is verified by running it on Windows.** The prototype in [ROADMAP.md](ROADMAP.md) exists to change that.

## 1. Conclusions

1. **Do not write a kernel driver.** Signing needs an EV certificate and an organisation account, and Microsoft now describes the lighter "attestation" route as being for testing (§4).
2. **Use Sandboxie as the first backend, installed by the user and unmodified.** It is the only open-source candidate found that redirects file and registry writes for ordinary Win32 programs. CLUCKBOX configures it, runs it and *checks* it. We cannot ship our own build of its driver (§2).
3. **Free Sandboxie protects writes well and reads poorly.** The mode that hides user files by default needs a paid supporter certificate. Without it, CLUCKBOX can block a list of folders, but it cannot offer "only what you explicitly allow" (§2.3).
4. **Microsoft Execution Containers (MXC) is a serious second backend.** It needs no driver of ours, is MIT-licensed and denies by default. It does *not* redirect writes, needs a recent Windows 11, and its release builds send mandatory telemetry, so only a telemetry-free build from source is acceptable (§3).
5. **CLUCKIFY cannot tell a sandboxed Firefox from the normal one today.** Its rules identify a program by path, and Sandboxie runs programs from their normal path. The first integration should use Sandboxie's own per-process network filter (§5).
6. **Firefox first for Cookie Guardian.** It lets an extension edit `Set-Cookie` before the cookie is stored. Chrome does not, for ordinary extensions (§6).

## 2. Sandboxie

Inspected: `sandboxie-plus/Sandboxie` at `8870cfd` (2026-12-19; latest release entry 1.19.2 / 5.74.2, 2026-12-14) and `sandboxie-docs` at `5eef290`.

### 2.1 Licence

| Part | Licence | Can CLUCKBOX use it? |
|---|---|---|
| Core: driver `SbieDrv`, service `SbieSvc`, `SbieDll` | GPLv3 or later [S1] | Compatible with GPLv3 |
| `QSbieAPI` (client library, Qt/C++) | LGPL [S1] | Compatible; useful as a reference |
| `SandMan` (the Plus interface) | Custom: non-commercial, name may not be changed, author may prohibit unofficial binaries [S2] | **No.** Do not copy code from it |
| Official binaries | Unmodified redistribution allowed free of charge [S2] | Prefer linking to the official download; do not bundle |

"Plus" and "Classic" share the same core and the same level of security [S3]. Classic's interface is no longer developed.

This matches CLUCKIFY's existing `THIRD_PARTY_NOTICES.md`: Classic yes, Plus no. The precise boundary is the **SandMan interface**, not the core that ships with Plus.

### 2.2 Why not fork it

The licence allows a fork of the core. Two things stop it in practice:

- a rebuilt driver must be signed by Microsoft before a normal Windows PC loads it (§4);
- the driver checks that privileged callers are signed Sandboxie binaries. The check is skipped only in Windows test-signing mode or with a developer certificate [S4].

So CLUCKBOX stays a *controller* that uses documented interfaces: `Sandboxie.ini`, `Start.exe`, and the exported `SbieApi_*` functions.

### 2.3 What works without a supporter certificate

CLUCKBOX must be fully useful with the free version. Checked in the driver source [S5] and the feature table [S6]:

| Need | Free? | Setting |
|---|---|---|
| Redirect file and registry writes | Yes | default |
| Contain child processes | Yes | default |
| Block chosen folders completely, reads included | Yes | `ClosedFilePath` |
| Kernel-level network rules per box | Yes | `NetworkEnableWFP` (global, **off by default**), `NetworkAccess` |
| Separate identity per box | Yes | `SandboxieLogon` (off by default) |
| Hide user files by default ("privacy mode") | **No** | `UsePrivacyMode`, `UseRuleSpecificity` |
| Hardened system-call mode, device restriction | **No** | `UseSecurityMode`, `SysCallLockDown`, `RestrictDevices` |
| Encrypted box, RAM-disk box | **No** | `ConfidentialBox`, `UseFileImage`, `UseRamDisk` |
| Forced proxy, DNS filtering | **No** (advanced tier) | `NetworkUseProxy`, `NetworkDnsFilter` |

**Trap.** If a certificate-only security option is set without a certificate, the driver lets the program start and **kills it after five minutes** [S5]. `ConfidentialBox` refuses to start at all. CLUCKBOX needs an explicit list of settings it never writes.

**Consequence for the brief (§4).** "Applications can read explicitly permitted host resources" describes an allow-list. The free version gives a deny-list. The interface must say *"these folders are blocked"*, never *"only these folders are visible"*.

### 2.4 Behaviour that shapes the design

| Finding | Consequence |
|---|---|
| On a Windows build the driver does not recognise, it **turns security isolation off for all boxes** and shows message SBIE1207 [S7] | A Windows update can silently weaken every box. Verification must be repeated whenever the Windows build or Sandboxie version changes, and strict boxes must refuse to start until it passes |
| `Start.exe` exit code 0 does not prove that termination, reload or deletion worked. Deletion finishes later, in the background [S8] | Always check the result itself: list the processes, look at the folder |
| `/listpids` and `/terminate` act in the caller's Windows session only [S8] | Report other sessions as unknown |
| Box processes run as **ANONYMOUS LOGON** (`S-1-5-7`) by default, or with a per-box SID when `SandboxieLogon=y`. If the per-box SID cannot be created it may continue with the anonymous one [S9] | Useful for telling boxes apart in the network layer, but the actual SID must be read back, never assumed |
| `SbieApi_QueryProcess(pid)` returns box name, image name and SID [S10] | This is the authoritative process identity; file names are not |
| The Windows DNS service (`\RPC Control\DNSResolver`) is open to boxes by default [S11] | Name lookups leave the box through a host service, outside the box's network rules: a **DNS leak path** unless closed |
| In a standard box, Sandboxie replaces the AppContainer tokens that Chromium-type browsers use for their own sandbox with a compatibility token [S12] | A browser in a box trades part of its own sandbox for Sandboxie's. It is not simply "both". Details, including a changed self-report: [docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md) |
| Windows still records which programs ran: Prefetch, taskbar data, page file, hibernation file [S13] | "Disposable" means the box's storage is gone, not every trace on the PC |

### 2.5 Security record

Between 11 and 16 October 2026 Sandboxie released fixes for ten security issues, including two sandbox escapes, an isolation bypass, a local elevation to SYSTEM and an arbitrary kernel write [S14]. Six of the ten were found by internal audit.

Two honest readings, both true:

- the project is actively maintained and audits itself;
- it is a large kernel driver plus a SYSTEM service whose port accepts connections from any local process [S14, S15]. **Installing it adds attack surface to the host.**

Policy: enforce a minimum version (1.18.7 / 5.73.7 or later), show the installed version, and never describe a Sandboxie box as safe for running known malware.

## 3. Microsoft Execution Containers (MXC)

Inspected: `microsoft/mxc` at `6ed7dd9` (2026-12-18). Generally available since 7 October 2026 [S16]. Not mentioned in the brief because it is new.

| | Finding |
|---|---|
| Licence | MIT [S17] |
| Mechanism on Windows 11 | AppContainer-based process container with file, network and interface policy [S16, S17] |
| Our own driver | Not needed |
| Network | Per-container WFP rules, IPv4 and IPv6, deny by default, no UAC prompt per launch [S18] |
| Proxy-only mode | Can allow exactly one loopback address and port, which matches CLUCKIFY's model [S18] |
| Children | Kept in a job that is killed when the controller exits [S19] |
| Clipboard | none / read / write / all [S20] |
| Requires | Windows 11 24H2 build 26100.9278, 25H2 build 26200.9278, or later [S21] |

**What it does not do**

- **No write redirection found.** Access is read-only, read-write or denied. A program that insists on writing to its own install folder gets "access denied", not a private copy. MXC therefore complements Sandboxie; it does not replace it.
- It targets tools and AI agents. How ordinary desktop programs and browsers behave in it is **[to test]**.
- The proxy path for a normal unpackaged program such as `Cluckify.exe` is documented as a *development and testing* option, because Windows cannot verify who owns the port [S18]. The stronger option gives the proxy a package or AppContainer identity.

**Telemetry.** Windows release builds send four "Required" events to Microsoft. Policy and consent settings do not switch them off, and release builds made from source also send them, unless built with an empty `MXC_TELEMETRY_COMPONENT_PATH` [S22]. That conflicts with the BAWK rule *no telemetry*. If MXC is used, CLUCKBOX must build it from pinned source with that value empty, and a test must confirm that it makes no connections (T-MXC-01 in [TESTING.md](TESTING.md)).

## 4. Driver signing

| Requirement | Finding |
|---|---|
| Certificate | An EV code-signing certificate is required to register and to submit [S23, S24] |
| Account | Microsoft Hardware Developer Program: an Entra ID administrator account and a legal contact who can sign "on behalf of your organization". Individual registration is not described [S24] |
| Attestation signing | Now described as *for testing purposes only*. Not for retail Windows Update [S23] |
| HLK-tested signing | The recommended route; needs a test lab setup [S23] |
| Test-signing mode | Works for development, but the user has to weaken Windows. Not acceptable for users |

**Decision: no own driver.** Revisit only if CLUCKBOX one day has an organisation behind it, funding and an external kernel review.

Ordinary programs are different. SignPath Foundation offers free code signing for qualifying open-source projects, with the foundation shown as publisher [S25]. That suits `cluckbox.exe`, and also "The Coop", which already requires signed releases.

## 5. Other Windows mechanisms

| Mechanism | Verdict |
|---|---|
| **AppContainer / LPAC directly** | A real boundary, but many Win32 programs fail in it. If we want it, MXC already packages it |
| **Win32 app isolation (MSIX)** | Still documented as preview [S26]; needs each program repackaged. Not for arbitrary programs |
| **Restricted tokens, integrity levels** | Useful building blocks, weak alone: low integrity limits writes, not reads. Not offered as a mode |
| **Job Objects** | Used for CPU and memory limits and to end process trees. **Not a security boundary** |
| **Minifilter, registry callbacks** | Kernel code: ruled out by §4 |
| **WFP filters from user mode** | Yes, proven in CLUCKIFY. No driver needed for allow and block |
| **Windows Sandbox** | The strongest practical option for unknown programs. Pro, Enterprise and Education only; not Home; one instance at a time [S27]. Networking is **on** by default [S28] |
| **Full Hyper-V VM** | Strongest isolation, heavy, and the user must supply Windows. Documentation only |
| **User-mode hooks, environment variables** | Never counted as security |

### CLUCKIFY, reviewed at `4ef25ad`

| Finding (in code) | Meaning for CLUCKBOX |
|---|---|
| WFP rules match `ALE_APP_ID` = program path only (`internal/wfpwrite`) | Locking `firefox.exe` locks **both** the boxed and the normal Firefox |
| The proxy also identifies clients by PID → path, and refuses a program bound to another port (`internal/appblock`) | Normal Firefox on 3686 and boxed Firefox on 3687 would conflict |
| At most 4 program rules (`canary.MaxApps`) | Not enough for one rule per box |
| The scope check rejects filters whose conditions it does not know | Good safety property. A box rule needs a deliberate extension there |
| Changes require an administrator prompt (`svcproto`) | A temporary rule per launch would mean a UAC prompt per launch |
| SOCKS5 supports CONNECT only, no UDP (`internal/proxy/socks5.go`) | In proxy-only boxes UDP is blocked: no QUIC, no WebRTC media, no game or voice traffic |
| No authentication on the loopback port | A box can reach every CLUCKIFY port unless its rules stop it |
| Proxifier's driver bypassed a locked program **[owner-tested]** | The same must be assumed for boxes until tested |
| ProtonVPN's rules opened loopback for a blocked program **[owner-tested]** | Test every box network rule with ProtonVPN on and off |

The pinned `tailscale/wf` library already defines `ALE_USER_ID` and `ALE_PACKAGE_ID`. Per-box rules by user SID (Sandboxie) or AppContainer SID (MXC) therefore need no new library. See [CLUCKIFY_INTEGRATION.md](CLUCKIFY_INTEGRATION.md).

### CLUCKNS, reviewed at `446c178`

Planning plus a preview. Two lessons carry over: a new unsigned program had its loopback UDP blocked by *something* on the PC **[owner-tested]**, and AdGuard, ESET and ProtonVPN have to be part of every test.

CLUCKNS as the system resolver **cannot apply a different DNS policy per box**: queries normally arrive from the shared Windows DNS service, not from the program. Per-box DNS has to come through the proxy, with names resolved remotely.

## 6. Browsers

| Capability | Firefox | Chrome / Edge |
|---|---|---|
| Edit or drop one `Set-Cookie` **before** it is stored | Yes: blocking `webRequest` [S29] | Not for normal extensions. Blocking `webRequest` remains only for policy-installed ones [S30] |
| Block requests by list | Yes | Yes, `declarativeNetRequest` [S30] |
| Remove a cookie **after** it is stored | Yes, partitioned ones included [S31] | Yes |
| Third-party cookies separated by default | Yes, Total Cookie Protection [S32] | No. Third-party cookies stay available by default [S33] |
| Other third-party storage separated | Yes [S34] | Yes, since Chrome 115 [S35] |
| Bounce-tracking protection | Strict mode: enabled. Standard release builds: **dry run only**, nothing is deleted [S36, S39] | Not researched |
| Strips tracking parameters from URLs | Strict mode only [S36] | No built-in equivalent found |
| Start with our extension from the command line | Test builds, or a signed extension | Removed from branded Chrome 137 and later [S37] |

Mozilla has stated that `webRequest` is not on a deprecation path [S38].

**Limits that apply to both**

- A cookie written by page script (`document.cookie`) never passes a response header. An extension can only remove it afterwards, so there is a short window in which the page can read it.
- First-party cookies set by a tracker hiding behind the site's own domain look first-party. CNAME checks catch some of them.
- Extensions cannot see into other programs. No claim is made for cookies outside the browser.

## 7. Reusable components and licences

| Component | Licence (LICENSE file read) | Use |
|---|---|---|
| uBlock Origin / uBO Lite | GPLv3 | **Recommend it alongside** instead of rebuilding ad blocking |
| Privacy Badger | GPLv3+ | Reference, possible reuse: learning from cross-site behaviour |
| Cookie AutoDelete | MIT | Reference, possible reuse: per-site keep lists. Maintenance state not checked |
| ClearURLs add-on and rules | LGPLv3 | Rules for tracking parameters |
| AdGuard CNAME trackers | MIT | CNAME-cloaked tracker list |
| Open Cookie Database | Apache-2.0 | Names and purposes of known cookies |
| Public Suffix List | MPL-2.0 | Correct "same site" decisions |
| arkenfox user.js | MIT | Reference for Firefox settings |
| Disconnect, DuckDuckGo Tracker Radar, Ghostery TrackerDB | **CC BY-NC-SA 4.0** | **Do not bundle.** The non-commercial term does not fit GPLv3 distribution |
| EasyPrivacy | Licence page not read | Decide before use |
| WinDivert | LGPLv3 or GPLv2 | Not needed |

CLUCKIFY's rule AD-8 applies here too: lists are not shipped in the program. The user picks them and sees the licence first.

This is an engineering reading of the licences, not legal advice.

## 8. Not researched yet

- How MXC behaves with ordinary desktop programs and browsers
- Whether WFP's `ALE_USER_ID` sees Sandboxie's per-box SID
- Sandboxie together with ESET, AdGuard and ProtonVPN on one PC
- Camera, microphone and screen-capture control in free Sandboxie
- Edge-specific and Brave-specific behaviour
- Whether MXC licences for bundled third-party parts add anything beyond MIT

## 9. References

| | |
|---|---|
| S1 | Sandboxie `SandboxiePlus/LICENSE`, `Sandboxie/install/LICENSE.TXT` – <https://github.com/sandboxie-plus/Sandboxie> |
| S2 | Sandboxie `LICENSE.Plus`, `SandboxiePlus/SandMan/LICENSE` |
| S3 | Sandboxie `README.md`, "Features" |
| S4 | Sandboxie `core/drv/util.c`, `MyIsCallerSigned` |
| S5 | Sandboxie `core/drv/process.c`, "check certificate"; `core/dll/net.c`; `core/svc/MountManager.cpp` |
| S6 | sandboxie-docs `Content/FeatureComparison.md` |
| S7 | Sandboxie `core/drv/process.c`, "If we don't have valid Dyndata"; sandboxie-docs `SBIE1207.md` |
| S8 | sandboxie-docs `StartCommandLine.md` |
| S9 | sandboxie-docs `SandboxieLogon.md`, `AnonymousLogon.md` |
| S10 | sandboxie-docs `SBIEDLLAPI.md` |
| S11 | Sandboxie `core/drv/ipc.c`; `install/Templates.ini` |
| S12 | sandboxie-docs `AppContainerTokens.md`, `FakeAppContainerToken.md` |
| S13 | sandboxie-docs `PrivacyConcerns.md` |
| S14 | Sandboxie `CHANGELOG.md`, 1.18.6 (2026-10-11) and 1.18.7 (2026-10-16) |
| S15 | Sandboxie `core/svc/PipeServer.cpp` |
| S16 | <https://blogs.windows.com/windowsdeveloper/2026/10/07/microsoft-execution-containers-policy-driven-containment-for-ai-agents/> |
| S17 | MXC `README.md`, `LICENSE.md` – <https://github.com/microsoft/mxc> |
| S18 | MXC `docs/backends/process-container/networking.md` |
| S19 | MXC `docs/backends/process-container/process-termination.md` |
| S20 | MXC `docs/backends/process-container/UIPolicy_Schema.md` |
| S21 | MXC `docs/backends/process-container/os-version-support.md` |
| S22 | MXC `docs/telemetry.md`, `README.md` "Telemetry" |
| S23 | <https://learn.microsoft.com/en-us/windows-hardware/drivers/dashboard/driver-signing-offerings> |
| S24 | <https://learn.microsoft.com/en-us/windows-hardware/drivers/dashboard/hardware-program-register> |
| S25 | <https://signpath.org/>, <https://signpath.org/terms> |
| S26 | <https://learn.microsoft.com/windows/win32/secauthz/app-isolation-overview> |
| S27 | <https://learn.microsoft.com/en-us/windows/security/application-security/application-isolation/windows-sandbox/> |
| S28 | <https://learn.microsoft.com/en-us/windows/security/threat-protection/windows-sandbox/windows-sandbox-configure-using-wsb-file> |
| S29 | <https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/webRequest/onHeadersReceived> |
| S30 | <https://developer.chrome.com/docs/extensions/develop/migrate/blocking-web-requests> |
| S31 | <https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/cookies> |
| S32 | <https://support.mozilla.org/en-US/kb/introducing-total-cookie-protection-standard-mode> |
| S33 | <https://privacysandbox.google.com/blog/update-on-plans-for-privacy-sandbox-technologies> |
| S34 | <https://hacks.mozilla.org/2021/02/introducing-state-partitioning/> |
| S35 | <https://developer.chrome.com/docs/privacy-security/storage-partitioning> |
| S36 | <https://source.firefox.dev/docs/toolkit/components/antitracking/anti-tracking/etp-matrix/index.html> |
| S37 | <https://groups.google.com/a/chromium.org/g/chromium-extensions/c/1-g8EFx2BBY> |
| S38 | <https://blog.mozilla.org/addons/2024/05/14/manifest-v3-updates/> |
| S39 | Firefox source, `nsIBounceTrackingProtection.idl` (mode 3 = dry run) – <https://github.com/mozilla-firefox/firefox> |
