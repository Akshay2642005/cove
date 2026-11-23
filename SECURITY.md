# Security Policy

## Supported versions

Security fixes are applied to the latest release on the default branch.

## Reporting a vulnerability

Please **do not** open a public issue for security vulnerabilities.

Report privately by emailing the maintainers or by using GitHub's private
vulnerability reporting feature on this repository. Include:

- A description of the vulnerability and its impact.
- Steps to reproduce (proof of concept if available).
- Affected versions or commits.
- Any suggested mitigations.

You can expect an acknowledgment within 72 hours and a status update within
7 days.

## Scope

In scope:
- Authentication and authorization bypasses.
- SSRF protection bypasses in the delivery engine.
- Signature verification weaknesses.
- SQL injection or data exposure.
- Secrets leakage in logs or error responses.

Out of scope:
- Denial of service via legitimate high-volume usage.
- Issues in third-party dependencies (report upstream).

## Disclosure

We follow coordinated disclosure. Please allow reasonable time to fix before
public disclosure. Credit will be given to reporters who request it.