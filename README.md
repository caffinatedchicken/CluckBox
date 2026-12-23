# CLUCKBOX downloads

**Prototype. It tests whether a box holds; it does not protect anything yet.**

Download `CluckBox-P0-windows-x64.zip`, unpack it, open a command prompt in the folder and run:

```
cluckbox status
cluckbox verify --control-only
```

This needs no Sandboxie. All steps, including the real test with Sandboxie: `P0_TEST.md` in the zip.

- Tested on Windows Server 2025 with Sandboxie Classic 5.74.2: 28 of 28 checks passed, three runs. **Not tested on Windows 11 yet.**
- The programs are not signed, so Windows may warn. Checksums are in `SHA256SUMS`.

---

**Dansk:** Prototype. Den *tester*, om en kasse holder, men beskytter ikke noget endnu. Pak zip-filen ud, og kør kommandoerne ovenfor. De kræver ikke Sandboxie.

SHA-256 of the zip: `de60ed6f06d24f14353c07521a3fc96f1e30397b5bf9fceffad97270c8296ce9`

Built from commit 07343ca on `p0-prototype`.

## Cookie Guardian 0.4.0 (Firefox)

`Cookie-Guardian-0.4.0.zip` – do not unpack; how to try it: [README](https://github.com/caffinatedchicken/CluckBox/tree/cookie-guardian/cookie-guardian)

SHA-256: `48a99e3529ada9c16641fcea83594a52b210d82497b590d24c0cfb4e515cbf39`
