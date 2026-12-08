# LanCartographer verification map

This directory is the maintained source for verifying LanCartographer's
user-facing behavior. Read this index, then use the matching feature file as
the recipe. `../SKILL.md` explains the `lcv` harness these recipes call.

## Baseline preconditions

- `export LCV_HOME=...` and `lcv up` (CLI) or `lcv up --gui` (rendered GUI)
  from this skill's `scripts/`, then `export LCV_RUN=<id>` and
  `eval "$(lcv env)"`.
- `lcv doctor` exits 0. It proves the binaries match the checkout, APPDATA
  is run-private, and the fixture owns `HTTP_PORT`, `TLS_PORT`,
  `TLS8443_PORT` (may be empty), `SLOW_PORT`, with `CLOSED_PORT` refused.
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
- Scan only `127.0.0.1/32` (or a smaller loopback set you own). The GUI and
  CLI always ask for authorization for it.
- Restore state a recipe mutated (theme, favorites, sessions) or start a
  new run; do not delete proof.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final
  screen: a shot before and after, or the CLI command with exit code and
  output.
- Side effects are proved by a second view: `lcv appdata` for files,
  `<label>.fixture` / `lcv fixture-log` for traffic, `lcv gui actions` for
  launched helpers, re-opening a saved file in the app.
- Any refusal, `No`, or Escape must leave the fixture log unchanged.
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
