# Comparing sessions across app versions · 2026-12-27

Ubuntu container on linux/amd64, Go 1.27.5, base `df710aa`. **Rendered GUI under
Xvfb with the `lcv` harness and its Linux shim, not native acceptance.**

## Rendered GUI

Both runs used a private APPDATA and an owned loopback fixture. A completed
`127.0.0.1/32` scan was saved. Two synthetic copies were made from it: one with
app version `0.0.9` and a changed page title, and one that also used the
`inventory-v2` marker.

| Step | `main` | Candidate |
| --- | --- | --- |
| Older app version as Before | Blocked: "Probe profiles or application versions differ." | One difference, plus a note naming both versions |
| Prepare rescan from it | Not run | Profile and source match; the same note appears |
| Redacted export | Unavailable | States that versions differ, without the version text |
| Older probe profile as Before | Not run | Blocked: "Probe profiles differ." |

On the candidate the fixture log stayed at five lines from the finished scan
through opening, comparing, preparing and exporting.

[Before](session-version-compat/before-light.jpg) · [Compared](session-version-compat/compared-light.jpg) · [Dark, with report](session-version-compat/compared-dark.jpg) · [Prepare rescan](session-version-compat/prepare-light.jpg) · [Profile mismatch](session-version-compat/profile-mismatch-dark.jpg)

## Marker check

`TestProbeMarkerMatchesProbeCode` hashes the Go tokens of the probe, liveness,
vendor, ARP and share sources. Tried by editing and restoring the files:

| Edit | Result |
| --- | --- |
| Comment added to `classify.go` | Pass |
| Service label changed in `classify.go` | Fail |
| Marker bumped without recording it | Fail |

It forces a decision but cannot tell whether that decision is right. It does not
cover enrichment logic in `internal/scan/engine.go`.

## Not run

Native Windows and macOS. Hosted CI is reported on the PR.
