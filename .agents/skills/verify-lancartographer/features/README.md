# LanCartographer verification map

This directory is the maintained source for verifying LanCartographer's
user-facing behavior. Read this index, then use the matching feature file as
the recipe. `../SKILL.md` explains the `lcv` harness these recipes call.

## Baseline preconditions

- `export LCV_HOME=...` and `lcv up` (CLI) or `lcv up --gui` (rendered GUI)
  from this skill's `scripts/`, then `export LCV_RUN=<id>` and
  `eval "$(lcv env)"` (`lcv env` prints `export ...` lines). Add
  `--tls8443` only for a recipe that needs a scan-side HTTPS certificate
  verdict (the engine tries HTTPS only on 443 and 8443).
- `lcv doctor` exits 0. It proves the binaries match the checkout, APPDATA
  is run-private, and the fixture owns `HTTP_PORT`, `TLS_PORT`,
  `SLOW_PORT` and `FULL_PORT`, with `CLOSED_PORT` refused. `TLS8443_PORT`
  is empty unless the run used `--tls8443`, and stays empty if 8443 was
  taken: report that bullet as skipped.
- Port states: `HTTP_PORT` and `SLOW_PORT` scan `open`, `CLOSED_PORT`
  `closed`, and `FULL_PORT` (a full accept queue, so a connect gets no
  answer) `timeout`. `FULL_PORT` is not logged in `fixture.log`.
- A fresh GUI run opens on **Before you scan**. Recipes that start "from the
  main window" assume `lcv gui click 640 463` (`I understand`) was done.
- The GUI window is pinned to 1280x760 at 0,0, light theme. Coordinates in
  every file assume that.
- Never drive an instance this run did not start.

## Driving conventions

- Every command is literal; keep quoted labels and flags unchanged.
- CLI steps go through `lcv cli <label> -- <flags>`; the binary already runs
  in CLI mode, so never pass `--cli`.
- GUI steps go through `lcv gui ...`. After each step that changes the
  screen, `lcv gui shot <label>` and read the shot before the next step.
  Dialog buttons move with text length; re-read them from the shot.
- Scan only `127.0.0.1/32`. The GUI and CLI always ask for authorization
  for it.
- `--win TITLE` (first, on any `lcv gui` subcommand) matches the start of a
  title: `--win "Check Service"`, never a regex. Xvfb has no window
  manager, so a covered window screenshots black; `lcv gui raise [--win T]`
  it (`click`, `fill`, `key` and `shot --win` raise automatically).
- To restart the app, use `File` > `Quit` (`lcv gui click 27 13`, then
  `lcv gui click 30 205`), then `lcv gui relaunch`: same run-private
  APPDATA, new `APP_PID`, window re-pinned. Never start `$GUI_BIN` by hand.
- Restore state a recipe mutated (theme, favorites, sessions) or start a
  new run; do not delete proof.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final
  screen: a shot before and after, or the CLI command with exit code and
  output.
- Side effects are proved by a second view: `lcv appdata` for files,
  `<label>.fixture` / `lcv fixture-log` for traffic, `lcv gui actions` for
  launched helpers, re-opening a saved file in the app.
- No traffic: count fixture-log lines before and after; a refusal or `No`
  must add zero lines. If the run was started with `--tls8443`, exclude
  listener `tls8443` (`grep -v '"tls8443"'`), because other runs'
  liveness sweeps dial the shared 8443. Escape does not close the gate
  dialogs (**Before you scan**, **Confirm scan target**).
- Record the feature ID and entry point with each artifact (`lcv note`).
- Report an unreachable entry point with the attempted command and the
  unmet precondition (for example "macOS only", "8443 was taken"). Do not
  report it as verified through a different entry point.
- Name the tier: CLI fixture, rendered GUI (Linux/Xvfb), native GUI.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the
user-visible behavior. It then uses exactly four H2 sections, in order:

1. `Sub-features`: short IDs, one line each.
2. `How to get to it (user POV)`: every user entry point.
3. `Driving it with lcv`: starts with `Preconditions:`, then labeled bullets
   that pair each user action with an exact command and an observable
   result.
4. `Gotchas`: traps that can waste or invalidate a run, including platform
   limits and open issues that touch the feature.

Keep implementation detail out unless it changes what the user sees.

## Features

<!-- index: one line per feature file, kept in sync with the directory -->

- [authorization.md](authorization.md): the first-run notice, **Confirm scan target**, the status reminder, About and the CLI `--i-am-authorized` gate.
- [scan.md](scan.md): choose a range and ports, scan, stop, and the input errors refused before the gate.
- [inventory-and-details.md](inventory-and-details.md): the inventory table, sorting, the details panel, port states and the name cache.
- [quick-actions.md](quick-actions.md): row menus and panel buttons for copy, Files, browser, Ping, Wake-on-LAN, shares and Check Service prefill.
- [check-service.md](check-service.md): the Tools window that diagnoses one endpoint through resolve, connect, TLS and HTTP after its own confirmation.
- [export-and-favorites.md](export-and-favorites.md): inventory export to CSV/JSON and saving and loading favorites.
- [sessions.md](sessions.md): saving scan sessions, comparing a before and after pair, and redacted evidence export.
- [cli-output-and-expectations.md](cli-output-and-expectations.md): the CLI table, `--json` output, `--expect` verdicts and exit codes.
- [appearance-and-about.md](appearance-and-about.md): the light/dark toggle, its persistence across a relaunch, and the About box.
- [macos-tools.md](macos-tools.md): the macOS-only Tools entries Internet Quality, Connections and Route & DNS.
- [windows-specifics.md](windows-specifics.md): `asInvoker`, `Elevate`, `needs elevation` and SMB share listing on Windows, plus the macOS `smbutil` counterpart.
