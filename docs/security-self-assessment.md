# Security self-assessment

Written by the project. It is not an independent audit.

## Metadata

| | |
|---|---|
| Software | https://github.com/vedadiyan/exql |
| Language | Go |
| Security provider | No. Applications can use expressions for decisions about access |
| Dependencies | `go.mod`. An SBOM is attached to each release |

## Overview

ExQL evaluates expressions inside the process of the application, with the same permissions.

### Actors

- **The application** provides variables, functions and usually the expressions, and is trusted.
- **Values of variables** can come from outside and are not trusted.

### Goals

- A mistake in an expression is an error, and not a value.
- Values cannot change the meaning of an expression.

### Non-goals

- Limits for the time or the memory of an evaluation.

## Security functions

- Expressions can only use the variables and functions that the application provides.
- Unknown functions, characters and comparisons without a meaning are errors.

## Known risks

- A variable that does not exist is `null`, so a misspelled name in `x != 'a'` is true.
- Expressions from outside can use much time and memory, for example with `time.sleep` or a regular expression. Do not evaluate them with the built-in libraries.
- `http.forwardedFor` uses `X-Forwarded-For`, which every client can set.
- `crypt` contains MD5 and SHA-1, which are not suitable for signatures or passwords.

## Development practices

Pull requests are tested with the race detector, vetted, and scanned with `govulncheck` and CodeQL. Dependabot proposes updates. CI actions are pinned to commits. Releases have a signed provenance attestation.

## Security issues

See [SECURITY.md](../SECURITY.md).
