# P0 – test on Windows

What you need: a **virtual machine** with Windows 11 (x64), a snapshot you can return to, `cluckbox.exe` and `cluckprobe.exe` in the same folder.

Why a VM: Sandboxie installs a kernel driver, and a system-wide service that any program can contact. Try it on your everyday PC only after the VM has passed.

The programs are not signed yet, so Windows may warn. Compare with `SHA256SUMS` first: `certutil -hashfile cluckbox.exe SHA256`

If Windows says "blocked by your organization's Device Guard policy", Smart App Control is probably on. Do **not** turn it off on your everyday PC for this test; use a VM.

## Step 1: without Sandboxie (about 10 seconds)

```
cluckbox status
cluckbox verify --control-only
```

Expected: `CONTROL ONLY: … work outside a box`. This shows that the test actions work on this Windows. An item that does *not* work here cannot be tested later either; the line says why.

## Step 2: install Sandboxie

Download **Sandboxie Classic** 5.74.2 or later (or Plus 1.19.2 or later) from <https://github.com/sandboxie-plus/Sandboxie/releases>. No certificate is needed.

`cluckbox status` should then show the version, five valid signatures, and that the network filter is off.

## Step 3: test the test

```
cluckbox verify --self-test
```

This uses a box that is **deliberately open**. Expected: many `FAIL` lines and at the end `SELF-TEST OK`. If it says `SELF-TEST FAILED`, stop: the verifier cannot be trusted on this PC.

## Step 4: the real test

Open the command prompt **as administrator**, otherwise the two HKLM checks and possibly the identity check are "not tested".

```
cluckbox verify --enable-wfp --repeat 3 --dns-name example.com
```

`--enable-wfp` lets the test turn on Sandboxie's global network filter; the old value is restored. `--dns-name` sends one ordinary name lookup.

| At the end | Meaning |
|---|---|
| `VERIFIED under the recorded conditions` | Everything was tested and held |
| `INCOMPLETE` | Nothing failed, but something could not be tested. **Not** the same as verified |
| `FAILED` | Something got through. The line names it |
| `FAILED: core isolation did not hold` | Sandboxie is not usable for this purpose with these settings |
| `NOT VERIFIED: problems` | For example, Proxifier or AdGuard was running |

## Step 5: change the conditions

Run step 4 again: as a normal user; with a VPN connected; after a Windows update.

## If something goes wrong

- Interrupted or crashed: `cluckbox cleanup`. A new test refuses to start until this is done.
- It creates only things named `CluckBoxTest-…` and a box named `Cluck_p…`. Your own boxes and files are not used.

## Results

One JSON file per run in `%LocalAppData%\CLUCKBOX\evidence`. They contain Windows build, versions, names of security and VPN programs that were running, settings and results, but no user name, computer name or IP address.

## What P0 does not test

COM, WMI and services as ways out · named pipes and shared memory · clipboard · devices · reading the memory of other programs · real internet traffic (the test uses the PC's own address) · a VPN dropping · browsers · CLUCKIFY. These follow in P2 and P3 (TESTING.md).

Checks marked "seen by probe" (reading and DNS) rest on the test program's own report, because the host cannot see a refused read. For reading, the report counts as "through" only if the secret's correct checksum comes back.
