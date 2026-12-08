# Authorization gate and first-run notice

Before anything is scanned, LanCartographer makes the operator acknowledge
the CFAA notice (`authz.Notice`). The GUI shows a one-time **Before you scan**
dialog and records `firstrun_seen` in `$APPDATA/LanCartographer/`. Any target
outside the local subnets, outside RFC 1918 space, or broader than a `/22`
opens **Confirm scan target**. **No** sends nothing and leaves the inventory
as it was. The status bar keeps a short reminder, and **Help > About
LanCartographer** repeats the full notice. The CLI refuses the same targets
with exit `2` and the notice on stderr unless `--i-am-authorized` is passed.
IPv6, IPv4-mapped and wider-than-`/12` targets are refused before any
confirmation in both surfaces. `127.0.0.1/32` always needs confirmation.

## Sub-features

- `authorization-firstrun`: the **Before you scan** dialog on a launch with no marker; only `I understand` closes it.
- `authorization-firstrun-seen`: `I understand` writes `firstrun_seen`, and a second launch with the same APPDATA shows no notice.
- `authorization-firstrun-write-failure`: if the marker cannot be written, an **Error** dialog says the notice will show again, and it does.
- `authorization-scan-confirm`: **Confirm scan target** shows the notice, the target and the reason.
- `authorization-scan-no`: **No** produces zero fixture events and leaves the inventory unchanged.
- `authorization-scan-yes`: **Yes** runs the scan.
- `authorization-scan-invalid`: unsupported targets go to the status bar with no dialog and no traffic.
- `authorization-status-reminder`: the status bar shows the standing reminder sentence.
- `authorization-about`: **Help > About LanCartographer** repeats `authz.Notice`.
- `authorization-cli-refused`: without `--i-am-authorized`, the CLI exits `2`, prints the notice on stderr, writes nothing to stdout and sends no traffic.
- `authorization-cli-authorized`: `--i-am-authorized` scans.
- `authorization-other-confirmations`: Check Service (`Check this service?`) and Wake-on-LAN (`Wake-on-LAN`) have their own confirmations. See `check-service.md` and `quick-actions.md`.

## How to get to it (user POV)

- Launch the app with an APPDATA that has no `LanCartographer/firstrun_seen` to see **Before you scan**.
- Type a range in the range combo and click `Scan` to see **Confirm scan target** when the range needs it. Pressing Enter in the range field does not start a scan.
- Look at the right end of the status bar for `Scan only networks you own or have authorization to inventory.`
- Choose `Help` > `About LanCartographer`.
- Run `lancartographer-cli --range CIDR ...`, or the app binary with `--cli` as its first argument, with or without `--i-am-authorized`.
- Check Service and Wake-on-LAN confirm on their own before sending anything. Their recipes are in `check-service.md` and `quick-actions.md`.

## Driving it with lcv

Preconditions:

- `lcv` is `.agents/skills/verify-lancartographer/scripts/lcv`. `lcv up --gui` was run, `LCV_RUN` is exported, `eval "$(lcv env)"` was done (it sets `HTTP_PORT`, `SLOW_PORT`, `CLOSED_PORT`, `APPDATA`, `RUN_DIR`, `GUI_BIN`, `DISPLAY`, `FIXTURE_LOG` and `EVIDENCE_DIR`), and `lcv doctor` exited 0.
- The window is on the **Before you scan** dialog, unless a bullet says otherwise. Do not click `I understand` until the first-run bullets ask for it.
- Count fixture lines with `wc -l < $FIXTURE_LOG` before each gate. The fixture's own `ready` line is already there (count 1), so "no traffic" means the count did not change, not that it is 0.
- Tier: all GUI bullets were proven as rendered GUI (Linux/Xvfb). CLI bullets were proven as CLI fixture. Run on `836408d`, plus harness commit `c37b818`; the first-run, marker-failure, confirm, No, Yes, Escape, IPv6, About and CLI bullets were re-run on `869a4aa`.

- **First-run notice.** Launch on a fresh APPDATA. Run `lcv gui shot firstrun && lcv appdata firstrun-before`. The shot shows the dialog `Before you scan` with the CFAA sentence, the italic line `You choose every range before it is scanned, and anything outside your local subnets asks for confirmation first.` and one button `I understand` at 640 463. The APPDATA listing is empty.
- **Escape does not dismiss it.** Press Escape. Run `lcv gui key Escape && lcv gui shot firstrun-escape`. The shot is pixel-identical to the previous one (`compare -metric AE` reports 0). Only `I understand` closes the notice.
- **Acknowledge.** Click `I understand`. Run `lcv gui click 640 463 && lcv gui shot firstrun-ack && lcv appdata firstrun-ack`. The dialog is gone and the main window shows `No hosts yet`. The listing shows `LanCartographer/firstrun_seen` (mode `-rw-------`, an RFC 3339 timestamp) in a `drwx------` directory.
- **Second launch skips it.** Quit and relaunch on the same APPDATA. lcv has no relaunch command, so start the binary yourself. Run `lcv gui click 27 13 && lcv gui click 30 205` (`File` > `Quit`), then `DISPLAY=$DISPLAY APPDATA=$APPDATA XDG_RUNTIME_DIR=$RUN_DIR/xdg LIBGL_ALWAYS_SOFTWARE=1 "$GUI_BIN" >"$RUN_DIR/app2.log" 2>&1 & echo $! >"$RUN_DIR/app2.pid"`, then `export DISPLAY; for i in $(seq 30); do xdotool search --onlyvisible --name '^LanCartographer$' >/dev/null && break; sleep 0.5; done; sleep 3; w=$(xdotool search --onlyvisible --name '^LanCartographer$' | head -1); xdotool windowmove $w 0 0 windowsize $w 1280 760; lcv gui shot second-launch`. The shot shows the main window with no **Before you scan** dialog.
- **Marker write failure.** In a new run (`lcv down && lcv up --gui`, then `export LCV_RUN=<new id>` and `eval "$(lcv env)"` again), block the marker directory before you acknowledge. Run `: > "$APPDATA/LanCartographer" && lcv gui click 640 463 && lcv gui shot firstrun-write-error && lcv appdata firstrun-write-error`. A dialog titled `Error` reads `Could not record that you saw this notice, so it will show again next launch: mkdir <APPDATA>/LanCartographer: not a directory`, with `OK` at 640 436 for an APPDATA path that wraps to three lines (the path is in the text, so a longer or shorter `LCV_HOME` moves `OK`; read it from the shot). The listing shows only the empty regular file `LanCartographer`. Fyne capitalizes the first letter; the Go string starts with lowercase `could not record`.
- **Notice returns after a failed write.** Click `OK` and quit, then relaunch as in the second-launch bullet with the blocker still in place. Run `lcv gui click 640 436 && lcv gui click 27 13 && lcv gui click 30 205`, then the relaunch command and `lcv gui shot firstrun-again`. **Before you scan** is shown again.
- **Status-bar reminder.** From the main window, run `lcv gui shot status-reminder`. At the bottom right, in warning orange, is `Scan only networks you own or have authorization to inventory.` It stays during and after scans and dialogs.
- **Confirm dialog wording.** Type the loopback target and the fixture ports, then click `Scan`. Run `lcv gui fill 110 48 "127.0.0.1/32" && lcv gui fill 620 88 "$HTTP_PORT,$SLOW_PORT,$CLOSED_PORT" && lcv gui click 274 49 && lcv gui shot scan-confirm`. The dialog `Confirm scan target` shows `authz.Notice`, then `You asked to scan 127.0.0.1/32, which is outside your local subnets, not private space, or broader than a /22.`, then `Scan anyway?`. The buttons are `No` at 606 484 and `Yes` at 673 484.
- **No sends nothing (empty inventory).** Click `No`. Run `b=$(wc -l < $FIXTURE_LOG); lcv gui click 606 484 && sleep 1 && lcv gui shot scan-no && echo "delta $(( $(wc -l < $FIXTURE_LOG) - b ))"`. The output is `delta 0`. The table still shows `No hosts yet` and the status bar shows `0 hosts` and `Ready`.
- **Yes scans.** Click `Scan`, then `Yes`. Run `lcv gui click 274 49 && lcv gui click 673 484 && sleep 6 && lcv gui shot scan-yes && lcv fixture-log`. Row 1 reads `localhost`, `127.0.0.1`, and in Ports the `$HTTP_PORT` and `$SLOW_PORT` numbers in ascending numeric order, with `Web` after `$HTTP_PORT` (for example `$HTTP_PORT Web, $SLOW_PORT` when `HTTP_PORT` is lower). `CLOSED_PORT` is not listed. The status bar shows `1 host` and `2 open ports`. The fixture log gains `connect` events on `http` and `slow` and one `GET /`.
- **No keeps an existing inventory.** With that row present, click `Scan`, then `No`. Run `b=$(wc -l < $FIXTURE_LOG); lcv gui click 274 49 && lcv gui click 606 484 && sleep 2 && lcv gui shot scan-no-kept && echo "delta $(( $(wc -l < $FIXTURE_LOG) - b ))"`. The output is `delta 0`. The row, `1 host`, `2 open ports` and the previous duration are unchanged.
- **Escape on the confirm dialog.** Click `Scan` and press Escape. Run `b=$(wc -l < $FIXTURE_LOG); lcv gui click 274 49 && lcv gui key Escape && lcv gui shot scan-escape && echo "delta $(( $(wc -l < $FIXTURE_LOG) - b ))"`. The dialog stays open and the output is `delta 0`. Close it with `lcv gui click 606 484`.
- **Unsupported target.** Enter an IPv6 range and click `Scan`. Run `lcv gui fill 110 48 "::1/128" && lcv gui click 274 49 && lcv gui shot scan-ipv6`. No dialog opens. The status bar shows `scan: only IPv4 ranges are supported, got ::1/128`, the inventory is unchanged, and the fixture count does not change.
- **About repeats the notice.** Choose `Help` > `About LanCartographer`. Run `lcv gui click 127 13 && lcv gui click 189 44 && lcv gui shot about`. The dialog `About LanCartographer` shows `LanCartographer 0.1.0 — LAN inventory.`, `MIT License.`, the CFAA sentence, and `Built for linux/amd64.`, with `OK` at 640 493.
- **CLI refused.** Run `lcv cli refused -- --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 200ms --json -`. The exit code is `2`, stdout is 0 B and `refused.fixture` has 0 lines. stderr is the CFAA sentence, a blank line, then `Range 127.0.0.1/32 requires confirmation. Re-run with --i-am-authorized if you have explicit authorization.`
- **App binary with --cli, refused.** Run `b=$(wc -l < $FIXTURE_LOG); APPDATA=$APPDATA "$GUI_BIN" --cli --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 200ms --json - >"$EVIDENCE_DIR/app-cli.stdout" 2>"$EVIDENCE_DIR/app-cli.stderr"; echo "exit $? delta $(( $(wc -l < $FIXTURE_LOG) - b ))"`. The output is `exit 2 delta 0`, with the same stderr as the CLI refusal and empty stdout.
- **CLI authorized.** Run `lcv cli authorized -- --range 127.0.0.1/32 --ports $HTTP_PORT,$SLOW_PORT,$CLOSED_PORT --timeout 300ms --json - --i-am-authorized`. The exit code is `0` and stderr is empty. stdout is a JSON array with one host, `"IP": "127.0.0.1"` and `"FoundVia": "tcp"`. `HTTP_PORT` is `open`, `"Web"`, with title `"LanCartographer fixture"`. `SLOW_PORT` is `open`, `"unknown"`. `CLOSED_PORT` is `closed`. `authorized.fixture` is not empty (7 events in the proving run).
- **CLI unsupported target.** Run `lcv cli ipv6 -- --range ::1/128 --ports $HTTP_PORT --timeout 200ms --json - --i-am-authorized`. The exit code is `2` and stderr is `lancartographer: scan: only IPv4 ranges are supported, got ::1/128`. The CFAA notice is not printed, and `--i-am-authorized` does not override this.
- **Cleanup.** Stop any app you relaunched, by its PID, before teardown. Run `p=$(cat "$RUN_DIR/app2.pid"); grep -q "$RUN_DIR" /proc/$p/cmdline && kill $p; lcv down`. `lcv down` reports `app (pid N) not running or not ours; skipped` for the PID it launched, then stops Xvfb and the fixture.
- **Native only (not run here): first-run on Windows and macOS.** Launch with a disposable `APPDATA`, click `I understand`, quit, and relaunch. Run (macOS, after `bash build/build.sh`) `tmp=$(mktemp -d)` once, then `APPDATA="$tmp/appdata" dist/LanCartographer.app/Contents/MacOS/LanCartographer` for each launch; on Windows, `$env:APPDATA = "$env:TEMP\lcvapp"` once, then `.\dist\LanCartographer.exe` for each launch (see `../SKILL.md`, "Native GUI"). The notice must not return. For the write failure, use a `0500` `LanCartographer/` folder as a normal user (see `docs/verification/firstrun-marker-2026-11-16.md`). The text should end in `permission denied`.

## Gotchas

- **chmod does not block root.** This container runs as root, and root ignores mode bits. With `chmod 0500` on `$APPDATA/LanCartographer`, `firstrun_seen` was written anyway and no error appeared. Use the regular-file blocker (`: > "$APPDATA/LanCartographer"`), which fails with `not a directory`. A `0500` folder giving `permission denied` is a non-root or native check.
- **lcv cannot relaunch the app.** After `File` > `Quit`, `lcv doctor` fails (`app pid N not running`, `main window not found`). The relaunched process is not tracked in `run.env`, so `lcv down` will not stop it; kill it by PID first. `lcv gui click/shot` still work because they find the window by title on `$DISPLAY`.
- **Doctor fails after a commit that touches no build input.** The doctor fingerprint includes `HEAD`. When another agent committed only `.agents/` and Markdown mid-run, doctor reported `checkout changed since build` although no Go input changed. Check `git show --stat HEAD` before rebuilding.
- **Neither dialog closes with Escape.** `Before you scan` is a custom dialog with no dismiss button, and `Confirm scan target` also ignored Escape under Xvfb. This differs from the generic "Escape leaves the fixture log unchanged" rule: the dialog stays open, so close it with `No`.
- **The fixture's `ready` line.** `FIXTURE_LOG` starts with one `ready` event. Compare line counts before and after, never against 0. `lcv cli` `.fixture` files already hold only the delta.
- **Inventory does not survive a relaunch.** The second launch starts at `No hosts yet`. That is expected: only sessions persist inventory.
- **No local subnets in this container.** The range combo starts empty (placeholder `Subnet, e.g. 10.0.0.0/24`). On a real desktop it is prefilled with a local subnet, and scanning that subnet may skip the confirmation. Never scan it here; type `127.0.0.1/32`.
- **Prompting depends on the current interfaces.** `onScan` checks the gate against the local subnets at click time, and a queued scan checks again at dispatch (`docs/verification/gui-subnet-scope-2026-11-24.md`). Xvfb cannot change interfaces mid-run, so that case is covered by focused tests only.
- **Button positions depend on text length.** `No`/`Yes` at 606/673 484 apply to `127.0.0.1/32`, and the marker-failure `OK` moves with the APPDATA path length. A longer CIDR rewraps the text and moves the buttons, so re-read them from the shot. The fixture ports appear in shots; they are loopback-only and safe to keep.
- **The status reminder is not `authz.Notice`.** The status bar uses the shorter sentence `Scan only networks you own or have authorization to inventory.` The full CFAA text appears only in **Before you scan**, **Confirm scan target**, About and CLI stderr. `authz_test.go` enforces the verbatim notice (AGENTS.md §1).
- **Platform labels.** About reads `Built for linux/amd64.` here and shows the native `GOOS/GOARCH` on Windows and macOS. This is rendered GUI (Linux/Xvfb) evidence, not native acceptance.
- **#95** phase 2 (native Windows 10 full matrix and Windows 11 smoke) gates the first `v*` tag. The Xvfb bullets here do not count as that evidence; rerun the first-run, confirm and About bullets natively. Phase 3 adds a one-shot CLI service check that must apply the same `NeedsConfirmation` policy and `--i-am-authorized` refusal shown here. Add CLI bullets when it lands.
- **#89** finding 8 (macOS SMB no-prompt timing) cannot be proven from the repo. A confirmed loopback scan never touches SMB on Linux, so this map does not cover it.
- **#125** proposes loading theme settings once at startup. That is the same startup path as `maybeFirstRun`, so rerun the first-run and second-launch bullets after it lands.
- **PR #124** (Fyne 2.8.3 to 2.8.4) can move dialog buttons. Re-measure `I understand`, `No`/`Yes`, `OK` and the Help menu after it merges.
