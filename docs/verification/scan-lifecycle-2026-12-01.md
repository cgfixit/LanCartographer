# Scan lifecycle and persistence verification

Candidate built from this branch on `main` at `3a97398` with Go 1.27.4 and
Fyne 2.8.2. Findings are numbered as in
[issue #89](https://github.com/cgfixit/LanCartographer/issues/89).

**Platform limit.** Everything below ran in a Linux container. The native GUI
ran under Xvfb with an uncommitted shim for the four Windows/macOS action
helpers. The shim makes Ping and Browser launch `true`, so the result shows
the app's own process handling, not Terminal or `cmd`. Windows and macOS
were not run. Hosted CI covers those builds.

## Fixture

- An owned HTTP server on `127.0.0.1:18080`. Every scan used `--ports 18080`
  or the GUI field set to `18080`.
- Target `127.0.0.0/24`. Local `iptables` DROP rules on `127.0.0.2`–`.255`
  turned those addresses into silent hosts. No packet left the container.
- A fresh, disposable `APPDATA` directory for each run.

## Native GUI (Xvfb)

| Mid-scan, light | Stopped, dark | Finished, light |
| --- | --- | --- |
| ![Scan at 35 percent with the loopback host listed](scan-lifecycle/quit-midscan-light.jpg) | ![Stopped scan showing Stopped 2.611s in the status bar](scan-lifecycle/stopped-dark.jpg) | ![Finished scan showing 8.024s](scan-lifecycle/finished-light.jpg) |

- **Quit during a scan (#17).** `names.json` held one current entry and one
  40-day-old entry, with its mtime set to 2026-01-01. The scan was started,
  then File → Quit was chosen at 35%.
  - `main`: the process exited 1.73 s after Quit and `names.json` was not
    written (mtime still 2026-01-01). The engine's deferred save never ran.
  - Candidate: the process exited 1.98 s after Quit and `names.json` was
    rewritten with the expired entry removed. Waiting is bounded at 5 s.
- **Launched helpers (#16).** After a full scan, the row's Ping action was
  clicked three times. `main` left three `<defunct>` children. The candidate
  left none.
- **Stop (#14).** In dark theme, Stop at about 2.5 s showed "Stopped ·
  2.611s", and it stayed for several 500 ms tick intervals. The race itself
  depends on timing, so the focused test below covers it.
- **Throttle catch-up (#6).** This fixture did not reproduce the stale row on
  `main`: the live host emits several events, and a later one falls outside
  the 120 ms window. The focused test is the evidence for this fix.
- The authorization dialog still appeared for `127.0.0.0/24` before any
  probe.

## CLI fixture

- `names.json` was seeded with a current entry and a 40-day-old entry, then
  `--range 127.0.0.1/32 --ports 18080 --i-am-authorized` was run. Only the
  current entry was left, the file mode was 0600, and no temporary file
  remained (#19, #20).
- `--json -` still reported `18080 open Web` with a page title through the
  32 KiB header cap (#18).

## Focused tests

These tests fail on `main` and pass on the candidate:
`TestThrottledEventPaintsOnLaterProgress` ("0 refreshes, want 1") and
`TestHTTPGetCapsResponseHeaders` ("accepted 40960 header bytes"). The new
`TestScanTickIgnoredAfterFinish`, `TestStopScanAndWait`,
`TestSave_DropsExpiredEntries` and the `appdata.WriteFile` tests pass. The
`hostcache` round-trip fixture moved from 1970 to a current timestamp,
because Save now drops expired entries.

## Lint

- `gofmt -l .` is clean.
- `go vet` is clean for windows and darwin (non-GUI packages, CGO off) and
  for linux with the shim (all packages, CGO on).
- staticcheck v0.8.2 is clean for the same targets, except
  `internal/winutil` `shareEnumTimeout` (U1000). That warning appears only on
  Linux and also appears on `main`.
- actionlint v1.7.12 with shellcheck 0.9.0 is clean, and so is zizmor 1.32.0
  `--offline --min-severity=low`.

## Desktop actions and cleanups (#12, #15, #23)

Before: the PR head at `5209921`, identical to `main` on these paths. After:
the commits that follow it. The
same Xvfb shim and fixture apply. `127.0.1.0/24` was silenced with a local
DROP rule.

| Wake-on-LAN, before (light) | After (light) | After (dark) |
| --- | --- | --- |
| ![Dialog offering 127.0.0.1:9](scan-lifecycle/wol-before-light.jpg) | ![Dialog offering 255.255.255.255:9](scan-lifecycle/wol-after-light.jpg) | ![Dark dialog offering 255.255.255.255:9](scan-lifecycle/wol-after-dark.jpg) |

- **Wake-on-LAN (#15).** A scan of `127.0.0.1/32` was followed by Load
  Favorites with one synthetic host, `198.51.100.20` with a MAC. The baseline
  offered to send the packet via `127.0.0.1:9`, the last scanned /32. The
  candidate offered `255.255.255.255:9`, because the host is on no local
  subnet. Every dialog was dismissed with No, so no packet was sent.
  Interface discovery finds no physical subnet in this container, so the
  directed-broadcast branch is covered only by `TestWOLBroadcast`.
- **Scanning hint (#23).** A scan of `127.0.1.0/24` was started, then the
  subnet field was edited to `10.9.9.0/24` and a column header was clicked.
  The baseline showed "Scanning 10.9.9.0/24…". The candidate kept "Scanning
  127.0.1.0/24…". Without the header click, neither build repaints the hint.

  | Before | After |
  | --- | --- |
  | ![Hint naming the edited field](scan-lifecycle/hint-before.jpg) | ![Hint naming the scanned range](scan-lifecycle/hint-after.jpg) |

- **First-run marker (#23).** With a fresh `APPDATA`, I understand created
  `LanCartographer/` with mode 0700 and `firstrun_seen` with mode 0600, and
  left no temporary file. A relaunch did not show the notice.
- **macOS elevation (#12).** `internal/winutil` and `internal/scan` vet clean
  for darwin, linux and windows. Both `IsElevated` readers check
  `runtime.GOOS == "windows"` first (`gui.go`, `scan/engine.go`).
- `TestWOLBroadcast` and `TestScanningHintNamesScannedRange` failed before
  their fixes: the first did not compile, and the second reported the edited
  field. Both pass after.
