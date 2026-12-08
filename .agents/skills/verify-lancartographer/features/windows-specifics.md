# Windows specifics: elevation, Remote Desktop, shares

On Windows the app runs `asInvoker` (never `requireAdministrator`). While the process is unelevated the toolbar ends with an optional `Elevate` button, and a MAC lookup that fails shows the text `needs elevation` in the MAC column and panel instead of a MAC. Clicking `Elevate` relaunches the same executable with the `runas` verb (a UAC prompt) and closes the unelevated window; a declined prompt shows an error dialog with `winutil: elevation request declined or failed: ...`. A host with 3389 open gets `Remote Desktop` in its `Host` menu and an `RDP` button in the details panel, both running `mstsc /v:<ip>`. The file manager is `Explorer` (`Open in Explorer`, `\\<ip>` or `\\<ip>\<share>`). When a scan finds 445 open, shares are listed with `NetShareEnum` using the current Windows token. Special (administrative) shares such as `ADMIN$`, `C$` and `IPC$` are dropped. A host that rejects the token gets one marker record, shown as `access denied` in the table's `Shares` column and `shares: access denied` in the panel. macOS lists shares with `/usr/bin/smbutil view -N //<ip>`, which never prompts for a password and keeps full names with spaces; there is no Elevate button or Remote Desktop on macOS. The status bar's share count leaves out the denial marker.

## Sub-features

- `windows-only-asinvoker`: the Windows executable's manifest requests `asInvoker`; nothing in the inventory workflow needs administrator rights.
- `windows-only-elevate`: an `Elevate` button at the right end of the toolbar, shown only on Windows and only while unelevated.
- `windows-only-elevate-relaunch`: `Elevate` starts an elevated copy through UAC and quits this window; a refusal shows an error dialog and keeps this window open.
- `windows-only-mac-needs-elevation`: a failed unelevated MAC lookup shows `needs elevation`. Such a host has no `Wake-on-LAN`/`Wake` and no vendor.
- `windows-only-rdp`: `Remote Desktop` (menu) and `RDP` (panel) for hosts with 3389 open, Windows only.
- `windows-only-explorer`: `Open in Explorer` and the `Explorer` button open `\\<ip>`; share `Open` opens `\\<ip>\<share>`.
- `windows-only-shares`: shares from `NetShareEnum` (name, type `disk`/`print`/`ipc`, remark, UNC), only when 445 is open.
- `windows-only-shares-denied`: the synthetic denial record, `access denied` / `shares: access denied`, whose `Open` opens the host path.
- `windows-only-macos-smbutil`: the macOS counterpart, `smbutil view -N`, with full names including spaces and URL-escaped `smb://` paths.
- `windows-only-native-gate`: native Windows acceptance (Windows 10 full matrix plus Windows 11 smoke, #95 phase 2) before the first `v*` tag.

## How to get to it (user POV)

- Start `LanCartographer.exe` normally (not "Run as administrator"). The toolbar shows `Check Service`, `Sessions`, `Export`, the theme button, then `Elevate`.
- Click `Elevate` and answer the UAC prompt.
- Scan a range. Unelevated MAC failures show `needs elevation` in the `MAC` column and in the details panel's `Identity` section.
- Right-click a host with 3389 open and choose `Remote Desktop`, or select it and click `RDP` in the details panel.
- Right-click a host and choose `Open in Explorer`, or click `Explorer` in the panel.
- Scan with 445 in `TCP ports`. Shares show in the `Shares` column and in the panel's `Shares` section, each with `Open` and a `Share` right-click menu (`Copy UNC`, `Copy name`, `Open in Explorer`).
- CLI: `lancartographer-cli.exe --range <cidr> --ports 445 --i-am-authorized` prints shares in the `SHARES` column (`name(type):remark`, or `shares: access denied`) and `needs elevation` in `MAC`.
- On macOS the same share listing appears after a scan with 445 open, with `Finder` in place of `Explorer`.

## Driving it with lcv

Preconditions:

- A run from `lcv up --gui`, with `export LCV_RUN=<id>`, `eval "$(lcv env)"` and `lcv doctor` exiting 0. Then `lcv gui click 640 463` (`I understand`).
- Linux is not Windows. The Linux build has no `Elevate`, hides `Remote Desktop`/`RDP`, labels the file manager `Files`, and records launch argv in `ACTION_LOG` instead of opening anything. Its share listing always fails and leaves the list empty. Every Windows-only state below is therefore loaded from a synthetic favorites file with loopback addresses and fake values. Loading it contacts nothing.
- The clipboard is read with `xclip`, and `DISPLAY` is not exported by `lcv env`: use `DISPLAY=$DISPLAY xclip -o -selection clipboard`.
- Synthetic favorites (write before loading; the app has not created the file yet in a fresh run):

  ```bash
  mkdir -p "$APPDATA/LanCartographer"
  python3 -I - "$APPDATA/LanCartographer/favorites.json" <<'EOF'
  import json,sys
  hosts=[
   {"IP":"127.0.0.1","Alive":True,"FoundVia":"tcp","Name":"localhost","MAC":"needs elevation","Vendor":"",
    "Ports":[{"Number":445,"State":"open","Service":"SMB","Title":""},{"Number":3389,"State":"open","Service":"RDP","Title":""}],
    "Shares":[{"Name":"","Type":"","Remark":"shares: access denied","UNC":""}]},
   {"IP":"127.0.0.2","Alive":True,"FoundVia":"tcp","Name":"","MAC":"","Vendor":"",
    "Ports":[{"Number":445,"State":"open","Service":"SMB","Title":""}],
    "Shares":[{"Name":"TEAM FILES","Type":"disk","Remark":"synthetic","UNC":"\\\\127.0.0.2\\TEAM FILES"},
              {"Name":"Print Queue","Type":"print","Remark":"","UNC":"\\\\127.0.0.2\\Print Queue"}]}
  ]
  json.dump(hosts,open(sys.argv[1],"w"),indent=2)
  EOF
  ```

- **No Elevate off Windows.** Look at the right end of the toolbar after `I understand`. Run `lcv gui shot wo-toolbar-no-elevate`. Tier: rendered GUI (Linux/Xvfb). The toolbar ends `Check Service`, `Sessions`, `Export`, `Dark theme`, with nothing after `Dark theme`.
- **Manifest is asInvoker.** Check the Windows executable's embedded manifest. Run `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o "$RUN_DIR/win/LanCartographer-cli.exe" ./cmd/lancartographer` from the repo root, then `grep -a -o 'requestedExecutionLevel level="[a-zA-Z]*"' "$RUN_DIR/win/LanCartographer-cli.exe"`, `file "$RUN_DIR/win/LanCartographer-cli.exe"` and `git status --short`. Tier: static check of a Linux cross-compile, not a runtime proof. The output is exactly `requestedExecutionLevel level="asInvoker"`, `file` reports `PE32+ executable (console) x86-64, for MS Windows`, and `git status --short` is the same as before the build.
- **Load the Windows-shaped inventory.** Choose `File` → `Load Favorites`. Run `lcv gui click 27 13`, `lcv gui click 63 162` and `lcv gui shot wo-fav-loaded`. Tier: rendered GUI (Linux/Xvfb). Two rows: `localhost`, `127.0.0.1`, MAC `needs elevation`, Vendor `—`, Ports `445 SMB, 3389 RDP`, Shares `access denied`; and `—`, `127.0.0.2`, `—`, `—`, `445 SMB`, `2 shares (TEA…` (truncated). The status bar reads `2 hosts`, `3 open ports`, `2 shares` (the denial marker is not counted). `lcv fixture-log` gains no event from loading (see Gotchas for foreign `tls8443` connects).
- **needs elevation hides Wake; the shim hides RDP.** Right-click the first row. Run `lcv gui rclick 230 167` and `lcv gui shot wo-row-menu-needs-elev`. Tier: rendered GUI (Linux/Xvfb). The menu is `Copy IP`, `Copy MAC`, `Copy name`, a separator, `Open in Files`, `Ping`, `Check service…`. It has no `Wake-on-LAN` (the sentinel is not a usable MAC). It also has no `Remote Desktop` even though 3389 is open, but that is the Linux shim (`rdpArgv` returns nil), not the sentinel; on Windows the same host shows `Remote Desktop`.
- **Copy MAC on the sentinel.** Choose `Copy MAC`. Run `lcv gui click 271 224` and `DISPLAY=$DISPLAY xclip -o -selection clipboard`. Tier: rendered GUI (Linux/Xvfb). The clipboard reads `needs elevation`, the literal sentinel text (see Gotchas).
- **Panel for the needs-elevation host.** Select the row. Run `lcv gui click 230 167` and `lcv gui shot wo-panel-needs-elev`. Tier: rendered GUI (Linux/Xvfb). `Identity` shows `IP 127.0.0.1`, `MAC needs elevation`, `Vendor —`, `Found via TCP connection`; the buttons are only `Files` and `Ping` (no `Wake`, no `RDP`); `Ports · 2 open of 2 probed` lists `445 SMB` and `3389 RDP`; `Shares` shows `shares: access denied` with an `Open` button.
- **Denial marker Open.** Click the marker's `Open`. Run `lcv gui click 1120 617` and `lcv gui actions`. Tier: rendered GUI (Linux/Xvfb). The action log gains `["explorer", "smb://127.0.0.1"]`, the host path, not a share.
- **Denial marker Share menu.** Right-click the marker. Run `lcv gui rclick 998 617`, `lcv gui shot wo-denial-share-menu`, `lcv gui click 1039 635` (`Copy UNC`) and `DISPLAY=$DISPLAY xclip -o -selection clipboard`. Tier: rendered GUI (Linux/Xvfb). The menu lists `Copy UNC`, `Copy name`, a separator, `Open in Files`. `Copy UNC` does nothing (empty UNC), so the clipboard still holds the previous value. `lcv gui rclick 998 617` then `lcv gui click 1048 718` (`Open in Files`) adds another `["explorer", "smb://127.0.0.1"]`.
- **Share names with spaces.** Select the second row. Run `lcv gui click 230 206` and `lcv gui shot wo-panel-shares-spaces`. Tier: rendered GUI (Linux/Xvfb). The panel shows `127.0.0.2`, buttons `Files` and `Ping`, and `Shares` with `TEAM FILES` / `disk · synthetic` / `\\127.0.0.2\TEAM FILES` and an `Open` button, then `Print Queue` below (partly below the fold).
- **Open and copy a spaced share.** Run `lcv gui click 1105 616` (`Open`) and `lcv gui actions`, then `lcv gui rclick 967 577`, `lcv gui shot wo-share-menu-spaces`, `lcv gui click 1008 595` (`Copy UNC`) and `DISPLAY=$DISPLAY xclip -o -selection clipboard`. Tier: rendered GUI (Linux/Xvfb). The action log gains `["explorer", "smb://127.0.0.2/TEAM%20FILES"]` (the macOS-style escaped URL the shim copies from `actions_darwin.go`), and the clipboard reads `\\127.0.0.2\TEAM FILES`. None of these actions adds a fixture event (see Gotchas for foreign `tls8443` connects).
- **Sentinel persists in saved data.** Remove the hand-written file so only the app can recreate it, then choose `File` → `Save Favorites`. Run `rm "$APPDATA/LanCartographer/favorites.json"`, `lcv gui click 27 13`, `lcv gui click 62 123`, then `grep -n '"MAC"\|Remark' "$APPDATA/LanCartographer/favorites.json"` and `lcv appdata wo-appdata`. Tier: rendered GUI (Linux/Xvfb). No dialog appears. The recreated file holds `"MAC": "needs elevation"` and `"Remark": "shares: access denied"` unchanged, and the listing shows `favorites.json` again.
- **No sentinel off Windows.** Scan loopback from the CLI. Run `lcv cli wo-cli-mac-blank -- --range 127.0.0.1/32 --ports $HTTP_PORT,$CLOSED_PORT --timeout 300ms --json - --i-am-authorized` and `lcv cli wo-cli-table -- --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 300ms --i-am-authorized`. Tier: CLI fixture. Both exit `0`. The JSON has `"MAC": ""`, `"Vendor": ""` and `"Shares": null`; the table header is `IP  NAME  MAC  VENDOR  PORTS  SHARES` with blank MAC and SHARES cells. Linux and macOS never write `needs elevation`.
- **Elevate on Windows.** Native only (not run here): build with `bash build/build.sh` (MSYS2 UCRT64, `CC=gcc`), then in PowerShell `python -I .agents\skills\verify-lancartographer\scripts\fixture.py --dir $env:TEMP\lcvfx` in one window and, in another non-elevated window, `$env:APPDATA = "$env:TEMP\lcvapp"; .\dist\LanCartographer.exe`. With computer use, confirm the toolbar ends with `Elevate` after the theme button. Click `Elevate` and choose `No` at UAC. An `Error` dialog shows `winutil: elevation request declined or failed: ...` and the window stays. Do not accept the prompt in the disposable-APPDATA run (see Gotchas). Started from an already-elevated PowerShell, the same command shows no `Elevate` button.
- **needs elevation on Windows.** Native only (not run here): in the unelevated PowerShell, set `$HTTP_PORT = (Get-Content $env:TEMP\lcvfx\fixture.json | ConvertFrom-Json).http` and run `.\dist\lancartographer-cli.exe --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 300ms --json - --i-am-authorized`, then scan the same range in the GUI (confirm `Yes`). If `SendARP` fails for the target, `MAC` reads `needs elevation` in JSON, table and panel, and `Wake-on-LAN` is absent. If it succeeds, the MAC is shown and no sentinel appears. Record which happened; do not claim the sentinel from the success case.
- **Remote Desktop on Windows.** Native only (not run here): load the synthetic favorites above (127.0.0.1 with 3389). The `Host` menu shows `Remote Desktop` between `Open in browser`/`Open in Explorer` and `Ping`, and the panel shows `RDP`. Both open `Remote Desktop Connection` for `127.0.0.1` (`mstsc /v:127.0.0.1`). Close it without signing in.
- **Explorer on Windows.** Native only (not run here): with the same favorites, `Open in Explorer` and `Explorer` open `\\127.0.0.1`; the `TEAM FILES` `Open` opens `\\127.0.0.2\TEAM FILES` (no URL escaping on Windows). The denial marker's `Open` opens `\\127.0.0.1`.
- **NetShareEnum on Windows.** Native only (not run here): on a disposable VM, as administrator, create a share with a space (`New-Item -ItemType Directory $env:TEMP\lcvshare; New-SmbShare -Name "TEAM FILES" -Path $env:TEMP\lcvshare -ReadAccess Everyone`), then scan `127.0.0.1/32` with ports `445`. The CLI `SHARES` cell and the panel list `TEAM FILES` (`disk`, UNC `\\127.0.0.1\TEAM FILES`); `ADMIN$`, `C$` and `IPC$` do not appear. Remove the share with `Remove-SmbShare -Name "TEAM FILES" -Force`. A real `access denied` needs a host that rejects the token; only provoke it on hardware you own.
- **smbutil on macOS.** Native only (not run here): follow `docs/verification/macos-smb-share-names-2026-11-25.md` (owned SMB fixture on loopback, `--ports 445`). Expect full names including repeated spaces and names over 48 bytes in CLI JSON and the panel, hidden `$` shares dropped, `Open in Finder` on a spaced share opening `smb://127.0.0.1/<escaped name>`, and no password prompt.
- **Native acceptance gate.** Native only (not run here): #95 phase 2 needs a Windows 10 full matrix and a Windows 11 smoke on the same build, covering every bullet above plus the quick-actions Windows launches, before the first `v*` tag. Record it as a new dated file in `docs/verification/`.

## Gotchas

- Everything Windows-specific is native only. The Xvfb tier proves only the shared rendering of the sentinel and the denial marker from synthetic data, the absence of `Elevate`, and the hidden RDP. A synthetic favorite is not evidence that `NetShareEnum`, `SendARP` or UAC work.
- `GOOS=windows CGO_ENABLED=0 go vet ./internal/winutil/... ./internal/probe/... ./internal/scan/...` passes here and is a lint, not a journey. The Windows GUI (`internal/gui`, CGO) cannot be vetted or built from Linux.
- The manifest check reads the tracked `cmd/lancartographer/resource.syso`, not `app.manifest`. CI does not check `resource.syso` for drift, so an `app.manifest` edit without regenerating would pass review but ship the old manifest. Never change the manifest to `requireAdministrator` to make a journey pass.
- `bash build/build.sh` on Windows runs `go generate ./...`, which rewrites `resource.syso` with bytes that vary by `goversioninfo` build. Do not commit that change.
- `Copy MAC` on a `needs elevation` host copies the text `needs elevation`, because the menu copies any non-empty value. Do not treat a clipboard value as a MAC without checking it.
- `Elevate` calls `ShellExecute` with `runas` and no arguments. An elevated process started that way typically does not inherit the parent's environment, so expect the elevated window to use the real `%APPDATA%` and show the real first-run state. To test elevated behavior with disposable data, start an elevated PowerShell, set `$env:APPDATA` there, and launch the exe directly. This is unverified on this platform; record what you see.
- A loopback scan on Windows reaches the machine's own SMB server on 445 and can list its real shares. Use a disposable VM or keep real share names out of shots.
- Share listing runs only when 445 is open, has a five-second limit, and on Windows is capped at 64 calls in flight across scans; when all are busy, new hosts skip shares silently. Other failures also leave the list empty instead of showing an error.
- The Linux shim builds `smb://` URLs like macOS, so the recorded `TEAM%20FILES` is the macOS escaping. Windows `Explorer` paths are unescaped UNC.
- The details panel's `Shares` section runs below the fold at 1280x760. `Print Queue` was only partly visible in this run.
- The macOS share listing now runs `/usr/bin/smbutil` with a 64 KiB output cap (#127), so the earlier suggestion about running it via `PATH` without a cap is resolved. The dated 2026-11-25 macOS record predates that and used a test-only `PATH` adapter, which an absolute path no longer picks up; a rerun needs another way to reach its fixture.
- #89 finding 8 (macOS SMB no-prompt timing) is not provable from the repo. Also from #89: macOS 27 can withhold ARP entries, so macOS hosts may show a blank MAC and vendor. That is not the Windows sentinel.
- #95 phase 2 (Windows 10 full matrix plus Windows 11 smoke) gates the first `v*` tag; until it runs, nothing here has native Windows acceptance. #95 phase 4 (Windows Connections) and phase 3 (one-shot CLI service check) will add Windows surfaces to re-map.
- #102 moves inventory store ownership to the UI thread, and #125 plans session and Check Service helper changes. Re-run the favorites-load bullets after either lands.
- Menu coordinates (`File` 27 13, `Load Favorites` 63 162) were re-measured on Fyne 2.8.4 (`a371767`) and are unchanged. Re-read the panel and share-row positions from a shot after the next Fyne bump.
- No-traffic rule: count fixture-log lines before and after (`lcv fixture-log | wc -l`); a menu, copy or recorded `Open` must add zero lines. The fixture's 8443 listener is opt-in (`lcv up --gui --tls8443`) and these recipes do not need it. If the run was started with `--tls8443`, exclude listener `tls8443` (`lcv fixture-log | grep -v '"tls8443"' | wc -l`), because other runs' liveness sweeps dial the shared 8443 (in the 2026-12-08 re-run one such connect appeared while only share menus were being clicked).
