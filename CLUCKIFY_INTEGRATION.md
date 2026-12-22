# CLUCKBOX ↔ CLUCKIFY

_Status: proposal, no code · 2026-12-21 · based on CLUCKIFY at `4ef25ad` (0.3 stage E)_

CLUCKBOX works without CLUCKIFY. Linked, a box can be tied to one CLUCKIFY port and its profile: VPN binding, encrypted DNS, filter lists, kill switch.

**A proxy setting is not containment.** A proxy setting asks a program to behave. Containment is when every other road is closed. The interface keeps the two apart.

## 1. The problem to solve

CLUCKIFY 0.3 recognises a program by its **path**. Sandboxie runs a program from its **normal path**:

```
C:\Program Files\Mozilla Firefox\firefox.exe   normal
C:\Program Files\Mozilla Firefox\firefox.exe   in box Cluck_browser1   ← same path
```

So today:

- locking Firefox in CLUCKIFY locks both of them;
- if normal Firefox is bound to 3686, CLUCKIFY's proxy **refuses** a boxed Firefox on 3687 ("bound to another CLUCKIFY endpoint");
- there is room for four rules in total.

Children with a different file name (`cmd`, `curl`, updaters) are CLUCKIFY's known stage F gap. A box helps here: the engine knows every process in it, whatever its name.

> **Direction since 2026-12-22:** the box connects to a gateway in CLUCKBOX, and the gateway connects to CLUCKIFY (BX-12, [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md) §3). In the steps below, "the CLUCKIFY port" of a box then means the gateway's port for that box. L2 becomes the authenticated link between the two programs.

## 2. Three steps

### L1: no change in CLUCKIFY

The box's own kernel rules do the enforcing. CLUCKIFY only provides the port.

```
boxed program ──▶ 127.0.0.1:3687 ──▶ CLUCKIFY profile ──▶ VPN / upstream / DoH
      └──✕── everything else: blocked by the box, IPv4 and IPv6, TCP and UDP
```

- CLUCKBOX writes: block all, allow TCP to `127.0.0.1:<port>`, close the Windows DNS path.
- The program must be told to use the port. For browsers CLUCKBOX sets it in the box's own browser profile, with names resolved through the proxy. Other programs need their own proxy setting; without one they have **no network**, and CLUCKBOX says so.
- Sandboxie's automatic proxy injection needs a paid certificate and is not used.

Limits of L1:

- **UDP does not work.** CLUCKIFY's SOCKS5 has no UDP. No QUIC (browsers fall back to TCP), no WebRTC calls, no voice chat. Blocked, not leaked.
- A program must not *also* be locked in CLUCKIFY to a different port. CLUCKBOX checks CLUCKIFY's rules and refuses to start with an explanation.

### L2: a read-only link

A small, read-only named pipe in `Cluckify.exe` (the program that owns the ports, not the service).

| Request | Answer |
|---|---|
| `hello` | version, protocol version |
| `endpoints` | for each port: address, profile name, running or not, adapter bound or not, encrypted DNS on or off, kill-switch state |
| `watch` | the same, sent when something changes |

- Read-only by design. CLUCKBOX can never change CLUCKIFY through it, so a bug here cannot open anything.
- Pipe access for the same user only; remote clients refused; size limits; unknown fields refused. Same style as `svcproto`.
- No visited addresses, no upstream passwords, no filter rules.
- Boxed programs must not reach the pipe. Probed.

**Knowing that it really is CLUCKIFY.** Before start, and while the box runs, CLUCKBOX checks that:

1. the process serving the pipe is the installed `Cluckify.exe` (path now, signature once releases are signed);
2. **the process listening on port 3687 is that same process.**

Point 2 closes a real gap: when CLUCKIFY is stopped, any program on the PC could listen on 3687, and the box is allowed to talk to that port.

### L3: CLUCKIFY recognises the box

An additional, independent lock in CLUCKIFY's service, for users who want two layers.

| Backend | Windows identity | WFP condition |
|---|---|---|
| sandboxie with `SandboxieLogon=y` | one SID per box | `ALE_USER_ID` |
| mxc | one AppContainer SID per container | `ALE_PACKAGE_ID` |

Both conditions exist in the `tailscale/wf` library CLUCKIFY already uses.

Needed in CLUCKIFY, as its own stage with its own test run:

- a new rule kind `box`, with a SID instead of a path;
- `canary.Scope` extended to accept exactly that shape and nothing else;
- a separate limit for box rules, so `MaxApps = 4` stays as it is;
- the proxy looks up the *box* of a client, not only its path;
- a persistent rule per box name, so an administrator prompt is needed when a box is created and not at every start.

**Do not build L3 before test T-NET-07 passes.** It is not known whether WFP sees Sandboxie's per-box SID. And because Sandboxie can fall back to the shared ANONYMOUS LOGON identity when it cannot create the SID, CLUCKBOX must read back the real SID and end the box if it is wrong.

## 3. Fail closed

| Event | Result |
|---|---|
| CLUCKIFY not running at start | Box does not start (Strict) or starts without network. The user is told which |
| CLUCKIFY stops while the box runs | Port closed, no other road. Dashboard: "No network: CLUCKIFY stopped" |
| VPN drops | CLUCKIFY's kill switch closes the connections, as today |
| Another program takes the port | Ownership check fails → the box is ended, whatever its type, with a critical warning |
| Sandboxie's network filter is off | Box does not start with a CLUCKIFY profile |
| Settings changed behind CLUCKBOX's back | Status falls to "Enabled but unverified"; Strict ends the box |

There is no "continue without protection" button. Whoever wants direct internet picks another profile and restarts the box.

**The gap in this table:** if another process grabs the port in the moment between two ownership checks, the box can send it data. L1 and L2 shorten that window but do not remove it. A password on the port would not remove it either: it proves the box to the proxy, not the proxy to the box. What does: Windows reserving the port for CLUCKIFY. See [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md).

## 4. DNS and CLUCKNS

| Set-up | Who looks up names | Per-box policy? |
|---|---|---|
| Box with a CLUCKIFY port, names sent to the proxy | CLUCKIFY profile (CLUCKDNS) | **Yes** |
| Box with normal network, CLUCKNS as system DNS | CLUCKNS, through Windows' DNS service | **No**: every program looks the same |
| Browser with its own DNS-over-HTTPS | The browser's provider | Switched off in browser profiles made by CLUCKBOX |

CLUCKNS can still be the resolver behind a CLUCKIFY profile. CLUCKBOX does not need to talk to CLUCKNS directly.

## 5. What the dashboard may say

| Text | Requires |
|---|---|
| "Proxy set" | The setting exists. Shown in neutral colour, never green |
| "Locked to CLUCKIFY 3687: verified" | Probe reached the port; probes for direct TCP, UDP, IPv6, DNS and other ports were blocked; the control run outside the box got through; port **reserved** for CLUCKIFY and its owner checked |
| "Locked to port 3687; owner checked, short gap possible" | The same, without the reservation |
| "Locked: unverified" | Rules read back, but the test result is missing or outdated |
| "VPN: according to CLUCKIFY" | CLUCKIFY's own status, marked as its statement and not CLUCKBOX's |

If IPv6 or the VPN is not available during the test, that line says **not tested**. It is never counted as passed.

## 6. Shared code

CLUCKNS already plans a shared module (`bawk/dnscore`). Candidates that would help CLUCKBOX: `i18n`, `notify`, the status and wording parts of `audit`, atomic settings files. Copy first and share later: a shared module makes sense when two apps really need the same change.
