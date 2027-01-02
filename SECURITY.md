# Security policy

## Supported versions

While `collections` is pre-1.0, security fixes apply only to the latest minor release and `main`. Earlier `0.x` releases
do not receive backports:

| Version | Supported |
| :--- | :--- |
| Latest `0.x` release | Yes |
| `main` branch | Yes |
| Earlier `0.x` releases | No |

## Reporting a vulnerability

Report suspected security vulnerabilities privately rather than opening public GitHub issues or discussions. Submit a
report through [GitHub Private Vulnerability Reporting](https://github.com/lock14/collections/security/advisories/new).

### Helpful details

Include any of the following details that help reproduce and triage the issue:

- Affected package and a brief description of the problem.
- A minimal Go reproducer or steps to reproduce.
- Expected impact such as denial of service, panic, or unexpected data exposure.

### Response expectations

Reports are reviewed on a best-effort basis with no fixed response SLA. Confirmed fixes land on `main` and ship in the
next release.
