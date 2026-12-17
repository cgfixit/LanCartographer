# Documentation and verification

Use the [README](../README.md) for features/builds, the
[User Guide](USER-GUIDE.md) for scan, session, Check Service and Internet Quality workflows,
[update guide](update-guide.md) for replacing builds, and
[contributor guide](../CONTRIBUTING.md#dependency-maintenance) for dependency
maintenance. [Support](../SUPPORT.md) and [security reporting](../SECURITY.md)
describe what to include and what to keep private.

## Verification records

Each record describes the source, artifact, platform and checks actually used.
Historical passes remain evidence of that run; they do not accept a newer
dependency set, native platform or downloaded release. Records dated before
2026-11-20 name `deploy/`, `packaging/`, `tests/` and `tools/`; those files
now live in [`build/`](../build), and the README images in
[`screenshots/`](screenshots).

| Record | Coverage |
| --- | --- |
| [Review session changes, 2026-12-17](verification/session-review-2026-12-17.md) | Category filters, device details, hidden selections and native redacted export |
| [Prepare a rescan, 2026-12-17](verification/session-rescan-2026-12-17.md) | Native preview, compatibility warning, field reuse, refusal and authorized loopback comparison |
| [Saving favorites, 2026-12-08](verification/favorites-save-2026-12-08.md) | Native macOS empty save, confirmation, first save, reload, and packaged loopback smoke |
| [Scan lifecycle and persistence, 2026-12-01](verification/scan-lifecycle-2026-12-01.md) | Quit mid-scan saves the name cache, launched helpers reaped, Stop status kept, header cap; Linux/Xvfb GUI and loopback CLI, Windows/macOS not run |
| [CLI scan arguments, 2026-11-28](verification/cli-scan-arguments-2026-11-28.md) | Invalid targets and stray arguments, loopback connection counts, and native inventory |
| [CLI JSON stdout, 2026-11-13](verification/cli-json-stdout-2026-11-13.md) | Packaged `--json -` writes only the inventory array to stdout; a refusal writes nothing |
| [Developer service ports, 2026-11-13](verification/developer-ports-2026-11-13.md) | Custom port list, rejected input, and Browser on a detected web port |
| [Targeted macOS ARP lookup, 2026-11-28](verification/targeted-arp-2026-11-28.md) | Owned cache hit and miss timings, packaged macOS 26 CLI comparison, and macOS 27 visibility limits |
| [GUI subnet authorization, 2026-11-24](verification/gui-subnet-scope-2026-11-24.md) | Network changes and failed discovery in the GUI test driver, plus packaged macOS scan and service confirmations on loopback |
| [Scan bounds, 2026-11-21](verification/scan-bounds-2026-11-21.md) | CLI rejects a zero or negative `--timeout` on a loopback fixture; Stop skips name and MAC lookups (focused test fails on `main`, passes here); Stop timing in the native app not measured |
| [Scan certificate expiry, 2026-11-20](verification/scan-cert-expiry-2026-11-20.md) | Loopback TLS fixtures on Linux: untrusted, expiring, expired and locally trusted certificates, equal connection counts before and after; native GUI not run |
| [Session certificate validation, 2026-11-21](verification/session-cert-validation-2026-11-21.md) | Crafted certificate text rejected on read instead of printed in a redacted report (focused test fails on `main`, passes here); staticcheck pinned to the `go.mod` toolchain; native GUI not run |
| [Session address move, 2026-11-20](verification/session-address-move-2026-11-20.md) | Synthetic sessions saved, reloaded, compared and reported on Linux; MAC pairing rules and redaction; native GUI not run |
| [macOS Connections, 2026-11-20](verification/connections-2026-11-20.md) | Owned IPv4/IPv6 sockets, manual refresh, exact inventory bridge and packaged smoke |
| [macOS Route & DNS, 2026-11-20](verification/route-dns-2026-11-20.md) | Native IPv4/IPv6 route reads, resolver configuration, observed localhost answers and Check Service |
| [macOS diagnostics closeout, 2026-11-20](verification/diagnostics-closeout-2026-11-20.md) | Combined package, approved live Apple measurement, inventory export and Sessions |
| [Saved-session size limits, 2026-11-20](verification/session-size-limits-2026-11-20.md) | Native Apple Silicon save/reload, both size ceilings, rejection, selected export, themes and Safari handoff |
| [golang.org/x update, 2026-11-16](verification/golang-x-2026-11-16.md) | x/sys, x/image, x/net, x/text to current; govulncheck clean, packaged smoke, full gate, native Check Service and loopback scan in light/dark |
| [Dependency refresh, 2026-11-01](verification/dependencies-2026-11-01.md) | Go 1.27.3/Fyne 2.8.2 package, owned CLI smoke, focused checks and native session dialogs/themes |
| [Loading IPv4 favorites, 2026-11-25](verification/ipv4-favorites-2026-11-25.md) | Mixed and missing files in the packaged Mac app, light and dark themes, IPv4 browser handoff and session preservation |
| [macOS SMB share names, 2026-11-25](verification/macos-smb-share-names-2026-11-25.md) | Live loopback SMB scan and CLI JSON before and after, full share names in the native Mac app in both themes, and packaged smoke |
| [CLI expectations, 2026-11-25](verification/cli-expectations-2026-11-25.md) | Packaged loopback checks for met, unmet, timed-out, refused and interrupted runs, plus the native inventory and Safari handoff |
| [Inventory row selection, 2026-11-26](verification/inventory-row-selection-2026-11-26.md) | Native before/after selection at the same cell after sorting, light and dark themes, and packaged loopback smoke |
| [TCP port observation, 2026-11-27](verification/port-observation-2026-11-27.md) | Local socket failure in packaged CLI, refusal controls, native port labels, and session comparison and export |
| [Main window flow, 2026-11-15](verification/ui-flow-2026-11-15.md) | Before/after inventory with the same sample data, first-run notice, stop/finish states, favorites/export regressions and the unchanged CLI table |
| [First-run marker write failure, 2026-11-16](verification/firstrun-marker-2026-11-16.md) | Native light/dark error dialog after a real click (redacted), focused test (fails on `main`, passes here) and Fyne-rendered `main` comparison |
| [Inventory table refresh, 2026-11-16](verification/inventory-refresh-2026-11-16.md) | Row preparation allocations, native sort and selection, IP-ordered persistence, and packaged loopback smoke |
| [Check Service, 2026-11-15](verification/check-service-2026-11-15.md) | Owned loopback fixtures for every stage outcome, rendered X11 GUI interaction (decline, prefill, Stop, close, quit), race-checked tests and stated platform limits |
| [Internet Quality, 2026-11-07](verification/internet-quality-2026-11-07.md) | Live Apple measurement, native stop/close, browser handoff and packaged loopback smoke |
| [Wi-Fi diagnostics, 2026-11-14](verification/wifi-diagnostics-2026-11-14.md) | Native before/after screenshots, live gateway replies, cancellation and packaged loopback smoke |
| [Indirect Go dependency refresh, 2026-11-14](verification/indirect-dependencies-2026-11-14.md) | Patched module selection, signed arm64 bundle, packaged CLI, and native theme, inventory and file-picker checks |
| [Saved sessions, 2026-11-01](verification/sessions-2026-11-01.md) | Owned service change, save/reload, coverage comparison, selected redaction/export, light/dark native interaction and explicit platform limits |
| [macOS packaging and native workflow, 2026-10-08](verification/macos-verification-2026-10-08.md) | Packaged CLI and native GUI results at the recorded revisions |
| [CSV export, 2026-10-13](verification/csv-verification-2026-10-13.md) | Historical CSV escaping/formula-prefix verification |
| [Discovery, 2026-10-13](verification/discovery-verification-2026-10-13.md) | Historical host-discovery verification |
| [HTTP probes, 2026-10-13](verification/http-verification-2026-10-13.md) | Historical bounded HTTP/TLS probe verification |

## Pending work

- [#95: roadmap](https://github.com/cgfixit/LanCartographer/issues/95), mirrored in the [network workbench plan](network-workbench-roadmap.md). macOS Connections, Route & DNS, and Check Service are shipped. Next are the second wave of macOS diagnostics, native Windows 10/11 acceptance before the first `v*` tag, a one-shot CLI service check and Windows Connections.
- [#89](https://github.com/cgfixit/LanCartographer/issues/89): remaining audit findings. [#102](https://github.com/cgfixit/LanCartographer/issues/102) and [#125](https://github.com/cgfixit/LanCartographer/issues/125): maintainability audits.

Check the linked issue/PR head before continuing work. Keep synthetic fixtures
and redacted reports separate from raw session files containing inventory and
source-interface addresses.
