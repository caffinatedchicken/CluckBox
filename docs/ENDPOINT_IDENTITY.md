# Is it really CLUCKIFY on that port?

_Investigation, 2026-12-21. CLUCKIFY at `4ef25ad`. No code, nothing tested on Windows._

## 1. The problem

A box may talk to exactly one address, for example `127.0.0.1:3687`. If CLUCKIFY stops, any program running as you can take that port, and the box would hand it its traffic. Checking who owns the port narrows the gap but always leaves a moment between two checks.

Two different questions are easily mixed up:

- **Is the proxy real?** (server identity): this is the port problem.
- **Which box is calling?** (client identity): useful, but does not solve it.

## 2. Options

| Option | Proves the proxy | Proves the box | Verdict |
|---|---|---|---|
| Check the port's owner before and during use | almost: leaves a gap | no | **Yes, as detection** |
| User name and password on the port (SOCKS5) | **no** | yes | Later, for the box question only |
| TLS to the proxy | yes | possible | **No**: the browser would need a certificate it trusts, meaning our own root certificate |
| **Chained proxy: CLUCKBOX holds the port itself** | **yes**, once the link to CLUCKIFY is authenticated | yes | **First choice** (§3) |
| Windows reserves the port for CLUCKIFY | yes, by prevention | no | Extra layer (§3b) |
| MXC's named proxy peer | yes, enforced by Windows | yes | Best where MXC is used |

### Why a password does not solve it

The client sends the password *to whoever is listening*. A false proxy simply says "welcome", and has the password as well. It is still useful for the other question: it stops other programs from using the box's port and lets CLUCKIFY see which box is calling.

Practical limits: Firefox can send SOCKS5 passwords only through an extension; Chrome's proxy settings do not support them. CLUCKIFY today accepts only connections without a password.

## 3. First choice: a chained proxy (the owner's idea, 2026-12-22)

```
[ box: browser ] -> [ CLUCKBOX gateway, own port per box ] -> [ CLUCKIFY port ] -> internet
```

CLUCKBOX opens the box's port **before** the box starts and keeps it until the box has ended. If CLUCKIFY stops, the port is still taken, by CLUCKBOX, which refuses every connection. No other program can step in.

What is left is the link between CLUCKBOX and CLUCKIFY. Both ends are our own programs, so there each can prove itself to the other, which a browser cannot do.

Also gained: one port per box, so the box is known without a password; and CLUCKIFY's proxy sees `cluckbox.exe` as its client, not a second `firefox.exe`.

Conditions and limits:

1. **If CLUCKBOX stops, the box must be ended at once**, because then the port is free again. How that is guaranteed when CLUCKBOX crashes is the open design question.
2. The gateway accepts only connections from processes in its own box, checked through the engine, not by file name.
3. Until the link to CLUCKIFY is authenticated on both sides, the race still exists there, only one step further out. The interface must not call it verified before that.
4. If the user has locked the same browser in CLUCKIFY, that lock also hits the boxed browser and blocks the gateway's port. CLUCKBOX detects this and refuses to start with an explanation.
5. Without CLUCKIFY the gateway connects directly, only if the user chose that profile, and the screen says "no CLUCKIFY". It never switches to this by itself.
6. The gateway forwards encrypted traffic. It cannot see cookies or page content, and it does not try to.

The port reservation below stays as an extra layer for programs that use CLUCKIFY without CLUCKBOX.

| ID | Test |
|---|---|
| T-GW-01 | CLUCKIFY stopped while the box runs: no connection, port still held |
| T-GW-02 | CLUCKBOX killed while the box runs: box ended; measure how long it took |
| T-GW-03 | Another box and a normal program try the box's port: refused |
| T-GW-04 | A false CLUCKIFY on the outer port: CLUCKBOX refuses it |

## 3b. Extra layer: reserve the port

The Windows Filtering Platform is asked not only when a program *connects*, but also when it *binds* a port and when it starts to *listen*. Both layers know the program's path and the port number. CLUCKIFY's service can therefore set:

> Port 3687: only `Cluckify.exe` may bind or listen. Everyone else is refused, also while CLUCKIFY is not running.

No moment is left in which another program can step in, and **no driver is needed**. The library CLUCKIFY already uses knows both layers (`ALE_RESOURCE_ASSIGNMENT`, `ALE_AUTH_LISTEN`).

Conditions:

1. **The program must be in a protected folder.** The rule recognises CLUCKIFY by its path. A portable `Cluckify.exe` in Downloads can be replaced by any program running as you, and the reservation would then protect the impostor. So: only for an installed copy under Program Files.
2. The rule must cover the port on *all* addresses, not just `127.0.0.1`.
3. It must be persistent (Strict Lockdown), otherwise it disappears with the service.
4. CLUCKIFY's scope check must be extended to accept exactly this form and nothing else.

What it does not stop: an administrator, or a program that injects code into the running `Cluckify.exe`.

## 4. Order

| Step | Where | Closes |
|---|---|---|
| E1 | CLUCKBOX: check port owner before start and while running; end the box on a mismatch | long gaps |
| E2 | CLUCKIFY: open its ports in "exclusive" mode | another program sharing the port *while CLUCKIFY runs*. Whether that is possible today is **to test** |
| E3 | CLUCKIFY: port reservation as its own stage, with approval and recovery like stages B–E | the rest |
| E4 | CLUCKIFY: password per box | which box is calling |

E2–E4 are changes to CLUCKIFY and belong in its roadmap. CLUCKBOX may say "locked to CLUCKIFY: verified" only with E1 **and** E3. With E1 alone the text is: *"locked to port 3687; owner checked, short gap possible"*.

## 5. Tests

| ID | Test |
|---|---|
| T-ID-01 | CLUCKIFY running: another program tries the same port, normally, on `0.0.0.0`, and with address reuse |
| T-ID-02 | CLUCKIFY stopped, port reserved: the same three attempts → refused |
| T-ID-03 | CLUCKIFY itself can start, stop and start again |
| T-ID-04 | After a Windows restart, before CLUCKIFY has started |
| T-ID-05 | ProtonVPN on and off (its rules opened loopback before) |
| T-ID-06 | No reservation: a false proxy takes the port → CLUCKBOX ends the box. Measure how long it took |
