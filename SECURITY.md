# Security Policy

## Scope and security fixes

This policy covers the `github.com/hhrutter/tiff` Go package: decoding and encoding.
Reports concerning older releases are welcome and help establish which versions are affected.

Security fixes are delivered in new releases. Only the latest release receives security fixes; there are no
maintenance releases or backports for older versions. Users should upgrade to the release identified in the security
advisory.

## What counts as a vulnerability

The decoder is designed to process untrusted TIFF files. The following are in scope:

- panics, hangs or excessive memory or CPU use caused by crafted input
- images returned without error that panic or misbehave when accessed, for example through `At`
- allocations or decompressed data that exceed the bounds documented in the README, for example block data beyond the
  size implied by a strip or tile
- panics in `Encode` or `EncodeAll` for a valid `image.Image`.

The following are usually out of scope:

- memory proportional to the image dimensions reported by `DecodeConfig` or `DecodeConfigAt`. The decoder imposes no
  absolute image-size cap; callers that decode untrusted files should check the configuration before decoding.
- slow decoding of large but valid files
- files that are rejected with an error, decode incorrectly or use unsupported features. Please report these as regular
  issues.
- vulnerabilities in dependencies such as `golang.org/x/image` that do not affect this package. Please report those
  upstream, and let us know if you believe this package is affected.

If you are unsure, report it. Minor issues may be fixed in a regular release without a separate advisory.

[pdfcpu](https://github.com/pdfcpu/pdfcpu) uses this package to import TIFF images. If a finding affects both, one report
here is enough.

## Reporting a vulnerability

Please do not report security vulnerabilities through public GitHub issues.

Use [GitHub private vulnerability reporting](https://github.com/hhrutter/tiff/security/advisories/new), or email
[security@pdfcpu.io](mailto:security@pdfcpu.io) if you cannot use GitHub reporting.

Please include what you know:

- affected version or commit
- API entry point and options used
- a minimal reproducer or input file, if it can be shared
- observed impact and any mitigation you have identified
- whether the issue is public, with links where available
- whether you suspect exploitation outside testing.

Incomplete reports are welcome.

## AI-assisted and automated reports

Reports found or written with the help of AI tools, fuzzers or other automated analysis are welcome and are assessed on
their merits. Please say so in the report. Before submitting, reproduce the issue yourself against the latest release
or current `master` and include a reproducer. Unverified tool output and reports that cannot be reproduced may be closed
without detailed assessment.

Please submit one report per root cause. Proposed patches are welcome as input; fixes are implemented by the
maintainer, and the reporter is credited with their consent.

## Response and coordinated disclosure

The maintainer aims to acknowledge reports within three business days and provide an update at least every seven
calendar days while assessment or remediation is active. These are communication targets, not guaranteed resolution
times. The project has one maintainer, so responses may be delayed.

The maintainer will coordinate disclosure timing with the reporter. Please allow time for assessment and remediation
before publishing technical details. Confirmed vulnerabilities are normally published through
[GitHub Security Advisories](https://github.com/hhrutter/tiff/security/advisories) with affected versions, impact and
the fixed release. A CVE ID is normally requested through GitHub when an advisory is published. Reporter credit is
included with the reporter's consent.

## Testing

Fuzz targets for decoding are part of this repository's tests (`reader_fuzz_test.go`).
