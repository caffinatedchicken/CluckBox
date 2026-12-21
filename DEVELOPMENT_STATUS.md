# Development status

## 2026-12-21 – prototype P0 (0.0.1-p0)

**No result from real Windows exists yet. Nothing may be called verified.**

| | |
|---|---|
| Built | `cluckprobe.exe` (28 checks), `cluckbox.exe` (`status`, `verify`, `cleanup`) |
| Backend | Sandboxie only. MXC and Windows Sandbox are not in the program |
| Works without a certificate | by design: a fixed list of permitted settings, checked by tests |

### Tested, and what that is worth

| What | Where | Result |
|---|---|---|
| Judgement, policy translation, reading box data, test servers | Linux, with race detector | pass |
| Fuzzing of the two parsers that matter most | Linux, 8 s each | nothing found; very short |
| Control run | **Wine 9, not Windows** | 19 of 28 actions work and are cleaned up |
| Whole sequence with a **stand-in** for Sandboxie | Wine 9 | pass: leaky box is FAILED, silent engine is not a pass, ignored setting stops the test, crash recovery works |
| Real Sandboxie | – | **not run** |
| Real Windows | – | **not run** |

Did not work in Wine, so completely untried: Task Scheduler, junctions, `\\localhost\C$`, volume names. The build machine had no network address, so IPv4, IPv6 and UDP are untried too.

### Bugs found by the stand-in tests, fixed

- If a program left the box *and* the probe's answer was missing, the verifier did not recognise its own stray process, and clean-up got stuck. The host now finds its processes itself.
- Clean-up trusted `schtasks`' exit code. It now also looks for the task's name.
- Evidence files could contain the user name and the PC's address through Windows' error messages. Now replaced.

### Expected trouble on real Windows (assumptions)

- The identity check reads another process's token and may need administrator rights; otherwise NOT TESTED.
- Microsoft Defender or ESET may react to an unsigned program that creates an autostart entry and a scheduled task.
- `net.dns`: closing `\RPC Control\DNSResolver` may not be enough, or may be overridden by Sandboxie's defaults.
- `fs.hardlink`: Sandboxie blocks folders by path; a hard link has another path. A real FAIL is possible here.

### Next

1. Control run on real Windows (no Sandboxie needed).
2. Self-test and three complete runs in a VM.
3. Only then: P0b (browser measurement) or P1.

`.github/workflows/p0.yml` can do 1 automatically and 2 in GitHub's throw-away VM (Windows Server, so it does not replace a Windows 11 VM). It has never been run.

### Investigated

- Browser protection inside a box: [docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md) → BX-10
- Port identity: [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md) → BX-11
- MXC: still an experiment. The proxy inside an MXC container can be bound to a *named* peer, which solves the port question there, but `Cluckify.exe` would need a package or AppContainer identity. A telemetry-free build has not been made.
