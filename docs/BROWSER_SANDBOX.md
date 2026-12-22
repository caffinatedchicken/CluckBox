# What happens to a browser's own sandbox inside a box

_Source study, 2026-12-21. Sandboxie at `8870cfd`, MXC at `6ed7dd9`. **Nothing here has been measured on Windows yet**; §4 is the measurement plan._

## 1. Short answer

A browser in a standard Sandboxie box is **not** "browser sandbox plus Sandboxie". Sandboxie has to weaken or replace parts of the browser's own protection to work. The browser may then **report protections that are not active**.

So: more protection for your *files*, probably less protection against a *malicious website that attacks the browser*. Which matters more depends on the use.

## 2. What the source shows

| # | Finding | Where |
|---|---|---|
| 1 | The driver clears process-level protection when a boxed program starts: Control Flow Guard and related bits, the signature level, and the ban on dynamic code | `core/drv/token.c`, `Token_AssignPrimaryHandle` |
| 2 | When a program asks to forbid dynamic code for itself, the call is swallowed and answered with "OK" | `core/dll/proc.c`, `Proc_SetProcessMitigationPolicy` |
| 3 | When the program then asks whether dynamic code is forbidden, **the answer is changed to yes**. The comment in the code says that only the report changes, not the enforcement | `core/dll/proc.c`, `Proc_GetProcessMitigationPolicy` |
| 4 | Requests for a real AppContainer are replaced by an ordinary copy of the token | `core/dll/proc.c`, `Proc_NtCreateLowBoxToken`, `Proc_CreateAppContainerToken` |
| 5 | For Firefox child processes started with `-sandboxingKind`, the restricted token that Firefox made is dropped | `core/dll/proc.c` |
| 6 | Sandboxie applies its own heavily restricted token and its file, registry and IPC filters to all processes in the box | `core/drv/token.c`; docs `IsolationMechanism.md` |

Findings 1–5 take something away; 6 adds something. They are not the same thing: a browser gives its *web page* processes far fewer rights than its main process, and that inner wall is what stops a hacked page from reaching the rest of the browser, such as cookies and passwords for other sites. Whether that inner wall still stands in a box is **the open question**. The source alone does not answer it.

**Consequence of finding 3:** `about:support` and `chrome://sandbox` inside a box are not evidence. Protection must be read **from outside the box**.

There is a free global setting, `DisableMitigationClearing=y` (core 5.74.2 and later), that switches off finding 1. Sandboxie's documentation describes it as a compatibility and diagnostic option. It does not affect findings 2–5.

## 3. Decision for now

**BX-10: private browsing does not use a Sandboxie box by default.**

| | Own browser profile (default) | Browser in a Sandboxie box (choice) |
|---|---|---|
| Browser's own sandbox | untouched | partly replaced |
| Cookies and history separate, can be thrown away | yes | yes |
| Locked to a CLUCKIFY port | by program path; affects all windows of that browser | per box |
| Hacked browser reaches your files | only what the browser can reach anyway | writes redirected, chosen folders blocked |
| Kernel driver required | no | yes |

The interface shows this table where the choice is made. This is a cautious default based on reading code, and it changes if the measurements say otherwise.

## 4. Measurement plan (P0b)

A small, read-only tool on the host lists every process of a browser with:

integrity level · restricted token yes/no · AppContainer yes/no · dynamic code forbidden · Control Flow Guard · win32k calls forbidden · signature rules · inside a job

| ID | Compare |
|---|---|
| T-BR-01 | Firefox, Chrome and Edge outside a box (reference) |
| T-BR-02 | The same in a standard box |
| T-BR-03 | The same with `DisableMitigationClearing=y`; also: does the browser still work? |
| T-BR-04 | A web page process may not open the browser's cookie file, in and out of a box |
| T-BR-05 | What `about:support` / `chrome://sandbox` claims, compared with T-BR-02 |
| T-BR-06 | The same in an MXC container: does the browser start, and can it still make its own AppContainers? |

Result: one table per browser and version. If page processes in the box are weaker than outside, the interface says so in one sentence, and the default stays.
