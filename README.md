# CLUCKBOX 🐔📦

*Part of the BAWK Collective.* Run Windows programs in a controlled box, and browse without being remembered. Free and open source (GPLv3), no telemetry, no accounts, no subscriptions, no cloud, no root certificates.

**CLUCKBOX itself is prototype P0.** It *tests* whether a box holds; it does not protect anything yet. First results on Windows Server 2025 and Windows 11 are in: see [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md).

> CLUCKBOX controls what applications can touch.
> [CLUCKIFY](https://github.com/caffinatedchicken/Cluckify) controls where applications can connect.
> [CLUCKNS](https://github.com/caffinatedchicken/CluckNS) controls how applications resolve the world.

> [LESSCLUCKED](https://github.com/caffinatedchicken/LessClucked) knows which addresses to stay away from.

Each one works on its own.

## Try now: Cookie Guardian for Firefox 🪦

A small add-on that needs neither CLUCKBOX nor the others.

- **Explains cookies** in plain language, and forgets every site you do not tick
- **A graveyard** with a headstone for every known tracker it buries
- **A no box** that lets cookies in, but does not send them back
- **CluckingPrints:** shows what makes your browser stand out from the crowd, and helps you blend in

It speaks Danish and English, sends nothing anywhere, and needs no account.

**[Download](https://github.com/caffinatedchicken/CluckBox/tree/downloads)** · **[How to try it](https://github.com/caffinatedchicken/CluckBox/tree/cookie-guardian/cookie-guardian)**

It is not signed yet, so Firefox only loads it temporarily and removes it when Firefox closes.

## What it will do

- **Boxes for ordinary programs.** Changes to files and the registry stay in the box. Throw the box away, or keep only what you approve.
- **A locked road to the internet.** Tie a box to one CLUCKIFY port. If the VPN or the proxy stops, the box has no network. It never falls back.
- **Cookie Guardian** in every box, so the browser remembers the sites you choose and forgets the rest. The [Firefox add-on](#try-now-cookie-guardian-for-firefox-) already works on its own.
- **Proof instead of promises.** A test program tries to break out of the box. The dashboard says "Verified" only if it failed to.

## How

CLUCKBOX does not reinvent the sandbox. It is meant to become an isolation and privacy platform with several engines, not another Sandboxie window. It controls and *checks* existing technology: [Sandboxie](https://github.com/sandboxie-plus/Sandboxie) first, possibly Microsoft Execution Containers (without telemetry) and Windows Sandbox later. It has no driver of its own.

## What it will not do

- Protect against malicious drivers or someone who already has administrator rights
- Make it safe to run malware on purpose. Use a virtual machine for that
- Remove every trace: Windows keeps its own records
- Read or filter cookies in encrypted traffic outside the browser
- Hide all your files from a boxed program. The free Sandboxie engine blocks the folders on a list; other files may be readable

## Documents

| | |
|---|---|
| [RESEARCH.md](RESEARCH.md) | What exists, what it can do, licences, sources |
| [ARCHITECTURE.md](ARCHITECTURE.md) | How it fits together, and why |
| [THREAT_MODEL.md](THREAT_MODEL.md) | What is protected against, and what is not |
| [ROADMAP.md](ROADMAP.md) | Stages, the first prototype, open decisions |
| [CLUCKIFY_INTEGRATION.md](CLUCKIFY_INTEGRATION.md) | Boxes on a CLUCKIFY port |
| [PRIVACY_ENGINE.md](PRIVACY_ENGINE.md) | Cookie Guardian and Supercookie Guardian |
| [TESTING.md](TESTING.md) | Tests and acceptance criteria |
| [docs/P0_TEST.md](docs/P0_TEST.md) | **Try the prototype**, step by step |
| [docs/BROWSER_SANDBOX.md](docs/BROWSER_SANDBOX.md) | What a box does to a browser's own protection |
| [docs/ENDPOINT_IDENTITY.md](docs/ENDPOINT_IDENTITY.md) | Is it really CLUCKIFY on that port? |
| [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md) | What has been tested, and where |

## Build

`./build.sh` (Go 1.24, no downloads) makes `dist/cluckbox.exe` and `dist/cluckprobe.exe`.

## Dansk

CLUCKBOX skal køre almindelige Windows-programmer i en lukket kasse og give dig en browser, der kun husker det, du vælger. Gratis (GPLv3), uden telemetri, konti eller abonnement. **Status: prototype P0.** Den *tester*, om en kasse holder, men beskytter ikke noget endnu.

**Cookie Guardian** kan du derimod prøve nu: en Firefox-udvidelse, der forklarer cookies, begraver trackere og viser, hvad der får din browser til at skille sig ud. [Hent den her](https://github.com/caffinatedchicken/CluckBox/tree/downloads), og se [hvordan](https://github.com/caffinatedchicken/CluckBox/tree/cookie-guardian/cookie-guardian).

WE ARE THE BAWK.
