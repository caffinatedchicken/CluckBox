# Rules for contributors and AI agents

Read README.md, ROADMAP.md and DEVELOPMENT_STATUS.md first. The rules of CLUCKIFY and CLUCKNS apply here too.

- **Evidence before features.** Nothing new until the current stage has Windows results in DEVELOPMENT_STATUS.md.
- **Keep four things apart, in code and in text:** requested · applied (read back) · enforced (by whom) · verified (by a test with a control run).
- **Wine, Linux and stand-in engines are not Windows evidence.** They test our own code only.
- **Never downgrade silently.** If something requested cannot be delivered, stop and name it. A weaker setting is the user's choice.
- **Unknown is not a pass.** No control run, no answer or an unreadable result = NOT TESTED.
- **Everything must work without a Sandboxie certificate.** Settings that need one are never written (`sbie.CertificateOnly`, tested).
- **Show the limits of each backend** where the user makes the choice. Do not add a button for something that does not work.
- **Cookie Guardian stays independent** of Sandboxie, CLUCKBOX and CLUCKIFY.
- **No own driver, no service, no telemetry, no root certificates.** MXC only as a build without telemetry.
- **Data from a box is untrusted:** size limit, strict format, never a path or command, cleaned before it is printed.
- **Journal first.** Write down what will be changed before changing it. Clean-up must be repeatable.
- **Global settings of other software** are changed only after consent and restored afterwards.
- Licences: GPLv3-compatible only; every dependency is listed in `third_party/README.md` before it is added. No code from SandMan.
- Documentation in English; the owner communicates in Danish. User interface in Danish and English from P1.
