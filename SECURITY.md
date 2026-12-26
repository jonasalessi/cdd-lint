# Security policy

## Supported versions

Only the latest release gets security fixes.

## Report a vulnerability

Do not open a public issue. Use the
[private report form](https://github.com/jonasalessi/cdd-lint/security/advisories/new).
Only you and the maintainer can read the report.

Include these facts:

- The output of `cdd version` and your operating system.
- The command, and the files or the repository that show the problem.
- What an attacker can do with it.

One person maintains this project, so there is no fixed response time. When
a fix is released, the advisory becomes public and names you, unless you do
not want that.

Report a vulnerability of the VS Code extension in the
[cdd-lint-vs-code](https://github.com/jonasalessi/cdd-lint-vs-code/security/advisories/new)
repository.

## Verify a release

Every archive has a signed build provenance:

```sh
gh attestation verify <archive> -R jonasalessi/cdd-lint
```
