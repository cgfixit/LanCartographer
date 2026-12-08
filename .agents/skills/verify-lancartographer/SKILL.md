---
name: verify-lancartographer
description: >
  Launch, drive and prove LanCartographer (Go + Fyne LAN inventory app and
  its CLI) against an owned loopback fixture with a run-private APPDATA,
  using the lcv harness and the per-feature map in features/. Use when you
  must show a change working in the real app or CLI, reproduce a bug,
  capture screenshots or CLI transcripts as evidence, or exercise a feature
  end to end before a PR. Pairs with lan-verify, which owns evidence tiers,
  the report format and dated records.
---

# Verify LanCartographer by driving it

`AGENTS.md`, `INVARIANTS.md` and `.agents/skills/lan-verify/SKILL.md` win
over this file. This skill is the *how*: start an isolated instance, drive a
feature the way a user would, capture proof. `lan-verify` is the *what
counts*: which tiers a change needs, how to report them, when to write a
dated record.

Surfaces, in order of what an agent can drive:

| Surface | Where it runs | Harness |
| --- | --- | --- |
| CLI (`lancartographer-cli`, or `--cli` first) | Linux, macOS, Windows | `lcv cli` (Linux tested; macOS expected to work) |
| Desktop GUI, rendered | Linux under Xvfb, with a build-time shim for the Windows/macOS action helpers | `lcv gui` |
| Desktop GUI, native | Windows 10/11, macOS 14+ | computer use + the fixture by hand (see "Native GUI") |
| Packaged macOS app | macOS | `bash build/build.sh` + `python3 build/macos-smoke.py dist` |

Linux is **not a supported desktop target**. The Xvfb tier renders the real
Fyne UI with Mesa and catches layout, flow, gate and persistence bugs; it is
not native acceptance. Report it as "rendered GUI (Linux/Xvfb)", never as
Windows or macOS evidence.

## Launch

The helper is `.agents/skills/verify-lancartographer/scripts/lcv`. Run it
from anywhere; it finds the repo from its own path.

```bash
L=.agents/skills/verify-lancartographer/scripts/lcv
export LCV_HOME=${LCV_HOME:-${TMPDIR:-/tmp}/lcv}   # runs/ and evidence/ live here
$L up            # CLI only: build, start fixture       (~2 s warm)
$L up --gui      # also build the GUI, start Xvfb + app  (first CGO build: 2-4 min)
$L up --tls8443  # add the shared 8443 listener (either form); see the table
export LCV_RUN=<id printed by up>                   # always, so parallel runs never cross
eval "$($L env)"                                    # exports HTTP_PORT, TLS_PORT, EVIDENCE_DIR, ...
```

What `up` does, all run-private under `$LCV_HOME/runs/<id>/`:

- Builds `bin/lancartographer-cli` with `CGO_ENABLED=0` (the non-CGO GUI
  stub; correct for the CLI tier). `--gui` also builds `bin/lancartographer`
  with CGO. Both use `go build -overlay` to hide the Windows COFF
  `resource.syso` (AGENTS.md §4) and, for the Linux GUI, to add
  `scripts/linux_gui_shim.go.in` as `internal/gui/verify_shim_linux.go`.
  **No tracked file is moved or written.**
- Starts `scripts/fixture.py` on `127.0.0.1` only:

  | Variable | Listener | Use |
  | --- | --- | --- |
  | `HTTP_PORT` | HTTP, title `LanCartographer fixture` | open port, `Web` label, page title, Browser action |
  | `TLS_PORT` | HTTPS, self-signed for `localhost`/`127.0.0.1` | Check Service TLS/HTTPS failure (untrusted) |
  | `TLS8443_PORT` | with `--tls8443` only: same cert on `8443`; empty without the flag or if 8443 was taken | scan-side cert expiry/trust (the engine only tries HTTPS on 443 and 8443) |
  | `SLOW_PORT` | accepts, never answers | HTTP timeouts, Stop, `unknown` service |
  | `FULL_PORT` | accept queue full, never accepts | port state `timeout` (not logged) |
  | `CLOSED_PORT` | reserved then released | port state `closed` (refused) |

  Every TCP accept and HTTP request is a JSON line in `FIXTURE_LOG`.
  `8443` is one port for the whole machine and every scan's liveness sweep
  dials it, so a `--tls8443` run also logs other runs' sweeps: there, count
  fixture events with `grep -v '"tls8443"'`.
- `APPDATA=$RUN_DIR/appdata`. The app writes to
  `$APPDATA/LanCartographer/` (`settings.json`, `favorites.json`,
  `names.json`, `firstrun_seen`, `sessions/`).
- `--gui`: picks a free display from `:90`, starts `Xvfb` (1440x900, no TCP),
  launches the app with `LIBGL_ALWAYS_SOFTWARE=1`, waits until the window
  `LanCartographer` is mapped **and painted** (screenshot has >200 colors),
  then pins it to `0,0` at **1280x760**. All GUI coordinates below assume
  that geometry.

Ready means `up` printed `lcv: ready: run=<id>` and `lcv doctor` exits 0.
A fresh run's first screen is the **Before you scan** dialog (first-run
notice), because the APPDATA is empty.

GUI build prerequisites on Debian/Ubuntu:
`apt-get install -y xvfb xdotool imagemagick xclip libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.
The CLI tier needs Go (version in `go.mod`), `python3`, `openssl`, `lsof`
and `jq`. A `dbus-launch` warning in `app.log` is harmless.

## Doctor

Run first, and again whenever anything looks off. Read-only.

```bash
$L doctor   # exit 0 = worth driving
```

It checks: the CLI (and GUI) binary exists; the checkout's build inputs are
unchanged since the build (a fingerprint of HEAD plus uncommitted non-doc
changes, because `-overlay` disables Go's VCS stamp; editing Markdown does
not stale a run); APPDATA is inside the run dir; the fixture PID is ours
and owns each listening port; `CLOSED_PORT` still has no listener; Xvfb and
the app PID are ours, the main window is visible and still pinned at
0,0 1280x760. A `FAIL` names the fix: `$L gui repin` for a moved or
widened window, `$L gui relaunch` after the app quit, otherwise
`$L down && $L up`.

## Drive

### CLI

```bash
$L cli <label> -- <flags...>    # returns the binary's exit code
```

Writes `<label>.cmd|.stdout|.stderr|.exit|.fixture` to the evidence dir.
`.fixture` holds only the fixture events that happened during that command,
so "a refused scan sent nothing" is a file with zero lines, not an
inference (in a `--tls8443` run, zero lines after `grep -v '"tls8443"'`).
The binary runs with cwd `$EVIDENCE_DIR/files`, so a relative `--json`
path lands there. Its name contains `cli`, so do not pass `--cli`.

```bash
$L cli refused    -- --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 200ms --json -
#   exit 2, CFAA notice + "Range 127.0.0.1/32 requires confirmation" on stderr,
#   empty stdout, 0 fixture events
$L cli authorized -- --range 127.0.0.1/32 --ports $HTTP_PORT,$SLOW_PORT,$CLOSED_PORT \
                     --timeout 300ms --json - --i-am-authorized
#   exit 0, one host 127.0.0.1 FoundVia tcp; HTTP_PORT open "Web" with Title
#   "LanCartographer fixture"; SLOW_PORT open "unknown"; CLOSED_PORT closed
#   (add $FULL_PORT for State "timeout")
```

Any port works for liveness: the engine dials `discover.DiscoveryPorts`
plus the selected ports. `127.0.0.1/32` always needs `--i-am-authorized`
(loopback is outside the local subnets).

### Rendered GUI (Linux/Xvfb)

Fyne draws its own widgets and exposes no accessibility tree, so the stable
handles are the fixed window geometry, visible labels in screenshots, and
side effects in APPDATA, the fixture log and the action log. Drive with
window-relative coordinates, then **screenshot and look** before trusting
the next step.

```bash
$L gui shot <label>              # EVIDENCE_DIR/<label>.png (main window crop)
$L gui click X Y | rclick X Y | dclick X Y
$L gui fill X Y "text"           # click field, select all, delete, type
$L gui type "text"               # type into the focused widget
$L gui key Return | Escape | Tab | ctrl+a
$L gui scroll X Y down 5         # mouse wheel; drag X1 Y1 X2 Y2 moves dividers
$L gui windows                   # Tools windows open as separate X windows
$L gui wait "Check Service"      # up to 15 s for a window
$L gui click --win "Check Service" X Y   # coordinates relative to that window
$L gui shot --win "Check Service" cs-1  # that window alone
$L gui raise --win "Sessions"    # bring a covered window back up
$L gui repin                     # main window back to 0,0 1280x760
$L gui relaunch                  # after File > Quit: same APPDATA, new APP_PID
$L gui actions                   # argv Ping/Browser/Files actions would have run
$L appdata <label>               # APPDATA listing, saved as evidence
```

Every `lcv gui` subcommand takes `--win TITLE` first; it matches the whole
title or its start (`Check Service` matches `Check Service — LanCartographer`)
and picks the newest such window. Without it the target is the main window.
There is no window manager under Xvfb: a window under another one
screenshots black and ignores focus, so `click`, `fill`, `key` and
`shot --win` raise their window first, and `raise` does it alone. A long
status-bar message can widen the main window; `shot` then warns and
`repin` restores the geometry.

Measured handles at 1280x760, light theme, Fyne 2.8.4 (re-measured on
`ac2ad29`, unchanged from 2.8.3):

| Control | X Y |
| --- | --- |
| Before you scan → `I understand` | 640 463 |
| Menu `File` / `Tools` / `Help` | 27 13 / 75 13 / 127 13 |
| `File` → `Sessions…` / `Export…` / `Save Favorites` / `Load Favorites` / `Quit` | 50 45 / 43 84 / 62 123 / 63 162 / 30 205 |
| Range combo entry (type a CIDR) | 110 48 |
| `Scan` / `Stop` | 274 49 / 350 49 |
| `TCP ports` entry / `Default ports` | 620 88 / 1221 89 |
| Toolbar `Check Service` / `Sessions` / `Export` / `Dark theme` | 888 49 / 1010 49 / 1106 49 / 1215 49 |
| First inventory row | 230 167 |
| Confirm scan target → `No` / `Yes` (for `127.0.0.1/32`) | 606 484 / 673 484 |
| Check Service window (620x560, `--win "Check Service"`) → `Host` / `Port` / `Check…` / `Close` | 348 102 / 215 141 / 310 221 / 512 533 |

Neither gate dialog (Before you scan, Confirm scan target) closes on
Escape; answer them with their buttons.

Dialogs are drawn inside the main window and centered; their buttons move
with the text length. For any dialog not in this table, take a shot and
read the button position from it. The feature files hold the rest.

The Linux shim makes Ping, Browser and Files/Explorer run
`scripts/record-action`, which appends the argv to `ACTION_LOG` and opens
nothing; Remote Desktop is hidden, as on macOS. The file-manager label reads
`Files` here instead of `Finder`/`Explorer`. Internet Quality, Connections
and Route & DNS are darwin-only: off macOS the Tools menu holds only
`Check Service…`.

### Native GUI (Windows, macOS)

`lcv gui` does not run there. Use computer use and the same fixture:

```bash
# macOS
bash build/build.sh
tmp=$(mktemp -d); python3 -I .agents/skills/verify-lancartographer/scripts/fixture.py --dir "$tmp/fx" &
APPDATA="$tmp/appdata" dist/LanCartographer.app/Contents/MacOS/LanCartographer
# Windows (PowerShell): python -I <same fixture.py> --dir $env:TEMP\lcvfx ;
#   $env:APPDATA = "$env:TEMP\lcvapp"; .\dist\LanCartographer.exe
```

Read the ports from `$tmp/fx/fixture.json`. Labels are the same as in the
feature files; coordinates are not. Stop only the PIDs you started.

## Evidence

Evidence goes to `$LCV_HOME/evidence/<run>/` and **survives `lcv down`**:
`meta.txt` (commit, build-input count, Go, OS, ports, start/stop time),
every `lcv cli` transcript, every `lcv gui shot`, `.appdata` listings,
`notes.md` (`$L note <label> "observation"`), and at teardown copies of
`fixture.log`, `actions.log` and `app.log`.

Proof standards:

- Drive the real user path: flags, menus, buttons, dialogs. Never call
  internal setters, never add a test-only hook to the app.
- Capture the action and the resulting state: shot before and after a
  click, CLI command plus exit code plus output.
- Verify side effects next to what is visible: `lcv appdata` for files the
  app wrote, `<label>.fixture` / `lcv fixture-log` for traffic, `lcv gui
  actions` for launched helpers. A dialog saying "Saved" is not proof that
  a file exists.
- No traffic before authorization: count fixture events before and after;
  a refusal or `No` adds none (excluding `tls8443` in a `--tls8443` run).
- Mocks only at existing production boundaries. The fixture is a real
  listener; the Linux action shim replaces helpers the platform lacks.
- Never scan anything but `127.0.0.1/32`. Never use the real APPDATA. No real host, MAC, SSID or hostname
  may appear in a shot or transcript (`localhost` is fine).
- Name the tier in the report (lan-verify §1). A Xvfb pass is not a native
  pass; a CLI pass is not a GUI pass.

Copy chosen images into `docs/verification/<topic>/` only when writing a
dated record (lan-verify §6). Never commit `$LCV_HOME`.

## Cleanup

```bash
$L down     # stops this run's app, Xvfb and fixture by recorded PID, after
            # checking each PID's command line still points into this run;
            # copies logs into evidence; deletes $LCV_HOME/runs/<id>
$L list     # live runs and kept evidence
```

Never `pkill` by name: another agent's run may be live. A failed `up` can
leave a half-built run; `$L down` with that `LCV_RUN` cleans it. Run `down`
after every failed iteration too, so broken attempts do not strand ports or
displays. Evidence directories are kept until you delete them yourself.

## Helpers

| File | What it is | Invocation |
| --- | --- | --- |
| `scripts/lcv` | the harness (bash) | `scripts/lcv help` |
| `scripts/fixture.py` | loopback fixture; `lcv up` starts it | `python3 -I scripts/fixture.py --dir DIR [--tls8443]` (writes `DIR/fixture.json` when ready) |
| `scripts/record-action` | Linux stand-in for Ping/Browser/Files | run by the app via the shim; reads `LCV_ACTION_LOG` |
| `scripts/linux_gui_shim.go.in` | Linux build shim, injected by overlay | never compiled from its own path; `.in` keeps `gofmt`/`go vet` off it |

## Feature map

`features/README.md` indexes one file per user-facing feature, each with
its entry points, an `lcv` recipe and the observable end state. A proof that
drives one convenient entry point is incomplete when the map lists others.
Update the map in the same PR as a change to the feature (labels, flags,
dialogs, entry points), and re-measure coordinates when layout changes.

## Do not

- Drive an instance this run did not start, or one `lcv doctor` fails on.
- Edit the shim to change behavior under test; it only replaces the
  platform action helpers.
- Commit the shim as Go source, the overlay, `$LCV_HOME`, or evidence with
  anything but loopback data.
- Change probe limits, the gate, or the manifest to make a journey pass.
  A journey whose precondition is missing fails, and the reason goes in
  that feature's Gotchas.
