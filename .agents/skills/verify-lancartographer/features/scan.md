# Scan a range

The user picks or types one IPv4 range and a TCP port list, clicks `Scan`, and
watches hosts and open ports fill the inventory table while the status bar
counts hosts, open ports and shares next to a progress bar and the elapsed
time. `Stop` cancels and leaves `Stopped · <duration>`. Bad port lists and
unsupported targets (IPv6, IPv4-mapped, broader than `/12`) are refused in
the status bar before the authorization prompt, and the current inventory
stays. The CLI runs the same engine with `--range`, `--ports`, `--timeout` and
`--concurrency`, or every local physical subnet when `--range` is omitted.

## Sub-features

- `scan-range` types a CIDR into the range combo (`Subnet, e.g. 10.0.0.0/24`).
- `scan-local-subnets` lists the local physical subnets in the combo and preselects the first.
- `scan-ports` edits `TCP ports`. A repeated port is probed once.
- `scan-default-ports` restores `21,22,23,80,135,139,443,445,515,631,3389,5357,8080,8443,9100`.
- `scan-invalid-input` rejects a bad range or port list in the status bar and sends nothing.
- `scan-unsupported-target` rejects IPv6, IPv4-mapped and broader-than-`/12` targets before confirmation and keeps the inventory.
- `scan-confirm` shows `Confirm scan target` for off-subnet targets. `No` sends nothing.
- `scan-live` fills the table and status bar during the scan and shows the duration at the end.
- `scan-stop` cancels a running scan and shows `Stopped · <duration>`.
- `scan-cli-range` takes `--range CIDR`, refuses without `--i-am-authorized`, and prints a table or `--json -`.
- `scan-cli-options` validates `--ports` and `--timeout` (greater than zero) and clamps `--concurrency` to 256.
- `scan-cli-args` exits 2 for a bare CIDR, an extra positional argument or an empty `--range`.
- `scan-cli-unsupported` exits 2 for unsupported targets without suggesting `--i-am-authorized`.
- `scan-cli-omitted-range` scans every local physical subnet, or exits 3 when there is none.

## How to get to it (user POV)

- Main window toolbar: the range combo (type a CIDR, or open the arrow for local subnets), then `Scan`. `Stop` sits next to it.
- `TCP ports` row under the toolbar: edit the entry, or click `Default ports`.
- After `Scan`, answer `Confirm scan target` with `Yes` or `No` when the range is outside the local subnets, not private, or broader than a `/22`.
- Terminal: `lancartographer-cli` (or the app binary with `--cli` first) with `--range`, `--ports`, `--timeout`, `--concurrency`, `--json` and `--i-am-authorized`.

## Driving it with lcv

Preconditions:

- A run from `lcv up --gui` (GUI bullets) or `lcv up` (CLI bullets), with `export LCV_RUN=<id>`, `eval "$(lcv env)"` and `lcv doctor` exiting 0.
- GUI bullets start from the main window after `lcv gui click 640 463` (`I understand`), with the window still 1280x760. Run the GUI bullets in the listed order: the unsupported-target bullets go last because they widen the window.
- Count fixture traffic with `lcv fixture-log | grep -v tls8443`. Other runs in the same container reach the shared 8443 listener.

- **Empty combo.** Open the range combo on Linux. Run `lcv gui click 214 48` and `lcv gui shot scan-combo`. Tier: rendered GUI (Linux/Xvfb). The combo shows the placeholder `Subnet, e.g. 10.0.0.0/24` and an empty list, because Linux reports no local subnets. Close the list with `lcv gui key Escape`.
- **Local subnet choices.** Native only (not run here): open the combo arrow on Windows or macOS. The list shows each local physical IPv4 subnet, and the first one is already in the field at launch. Do not scan it. Verification scans only `127.0.0.1/32`.
- **Empty range refused.** Click `Scan` with the range empty. Run `lcv gui click 274 49` and `lcv gui shot scan-empty-range`. Tier: rendered GUI (Linux/Xvfb). The status bar shows `invalid subnet: netip.ParsePrefix(""): no '/'`, no dialog opens, and the fixture log gets no new events.
- **Confirm, then No.** Enter the loopback target and a port list that repeats `HTTP_PORT`, then click `Scan`. Run `lcv gui fill 110 48 "127.0.0.1/32"`, `lcv gui fill 620 88 "$HTTP_PORT,$SLOW_PORT,$CLOSED_PORT,$HTTP_PORT"`, `lcv gui click 274 49` and `lcv gui shot scan-confirm`. Tier: rendered GUI (Linux/Xvfb). `Confirm scan target` shows the CFAA notice, `You asked to scan 127.0.0.1/32, which is outside your local subnets, not private space, or broader than a /22.` and `Scan anyway?`. Then run `lcv gui click 606 484` (`No`) and `lcv gui shot scan-declined`. The table still reads `No hosts yet`, the status bar reads `Ready`, and the fixture log has no new non-8443 events.
- **Live fill.** Confirm the scan and capture it while it runs. Run `lcv gui click 274 49`, `lcv gui click 673 484` (`Yes`) and `lcv gui shot scan-live` within about a second. Tier: rendered GUI (Linux/Xvfb). `Scan`, `TCP ports` and `Default ports` are disabled. `Stop` is red and enabled, a progress bar shows `0%`, row `127.0.0.1` already lists `<HTTP_PORT> Web`, and the status bar reads `1 host`, `1 open port`, `0 shares`, `Scanning · 1s`.
- **Finished scan.** Wait for the scan to end. Run `sleep 3` and `lcv gui shot scan-done`. Tier: rendered GUI (Linux/Xvfb). The progress bar is gone, the row reads `localhost`, `127.0.0.1` and both open ports in ascending port-number order (`<HTTP_PORT> Web` and the bare `<SLOW_PORT>`, whichever number is lower first), and the status bar reads `1 host`, `2 open ports`, `0 shares` and a duration such as `1.811s`. The fixture log shows connects on `http` and `slow` and one `GET /`.
- **Repeated port kept once.** Select the host. Run `lcv gui click 230 167` and `lcv gui shot scan-details`. Tier: rendered GUI (Linux/Xvfb). The panel heading reads `Ports · 2 open of 3 probed` (four ports typed, three distinct), lists `<HTTP_PORT>  Web  —  LanCartographer fixture` and `<SLOW_PORT>` in port-number order, each with `Check…`, and shows `Closed: <CLOSED_PORT>` once.
- **Invalid ports keep the inventory.** Enter an out-of-range port and scan. Run `lcv gui fill 620 88 "$HTTP_PORT,70000"`, `lcv gui click 274 49` and `lcv gui shot scan-bad-ports`. Tier: rendered GUI (Linux/Xvfb). The status bar shows `TCP ports: invalid port "70000"`, no dialog opens, the previous row and counts stay, and the fixture log gets no new events.
- **Default ports.** Restore the profile. Run `lcv gui click 1221 89` and `lcv gui shot scan-default-ports`. Tier: rendered GUI (Linux/Xvfb). The entry reads `21,22,23,80,135,139,443,445,515,631,3389,5357,8080,8443,9100`. The previous status error stays until the next `Scan`.
- **Stop mid-scan.** Start a loopback scan and stop it at once. Run `lcv gui fill 620 88 "$HTTP_PORT,$SLOW_PORT"`, `lcv gui click 274 49`, then `lcv gui click 673 484 && sleep 0.15 && lcv gui click 350 49`, then `sleep 1.5` and `lcv gui shot scan-stopped`. Tier: rendered GUI (Linux/Xvfb). The status bar reads `Stopped · <duration>` (for example `Stopped · 858ms`) and keeps it across later ticks, `Scan` is enabled again, `Stop` is disabled, and the row keeps the ports already found but its name stays `—`, because enrichment did not run.
- **IPv6 refused.** Type an IPv6 prefix and scan. Run `lcv gui fill 110 48 "::1/128"`, `lcv gui click 274 49` and `lcv gui shot scan-reject-ipv6`. Tier: rendered GUI (Linux/Xvfb). The status bar shows `scan: only IPv4 ranges are supported, got ::1/128`, no `Confirm scan target` appears, the inventory and counts stay, and the fixture log gets no new events.
- **Too broad refused.** Type a loopback `/8` and scan. Run `lcv gui fill 110 48 "127.0.0.0/8"`, `lcv gui click 274 49`, `lcv gui shot scan-reject-broad` and `lcv gui windows`. Tier: rendered GUI (Linux/Xvfb). The status bar shows `scan: range too large: 127.0.0.0/8 spans 16777216 addresses; maximum is /12 (1048576 addresses)` with no dialog and no traffic. `lcv gui windows` now reports a window wider than 1280 (1454 and 1511 measured in two runs; the width follows the whole status-bar text, including the elapsed or `Stopped · ...` label).
- **IPv4-mapped refused.** Type a mapped prefix and scan. Run `lcv gui fill 110 48 "::ffff:127.0.0.1/128"`, `lcv gui click 274 49`, `lcv gui shot scan-reject-mapped` and `lcv gui windows`. Tier: rendered GUI (Linux/Xvfb). The status bar shows `scan: only IPv4 ranges are supported, got ::ffff:127.0.0.1/128; pass the IPv4 prefix instead of an IPv4-mapped IPv6 prefix` with no dialog and no traffic. The window is now wider than the 1440 Xvfb screen (1589 and 1645 measured in two runs), and the right side of the toolbar is past the screen edge.
- **CLI refusal.** Scan loopback without authorization. Run `lcv cli scan-cli-refused -- --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 200ms`. Tier: CLI fixture. Exit `2`, empty stdout, stderr holds the CFAA notice and `Range 127.0.0.1/32 requires confirmation. Re-run with --i-am-authorized if you have explicit authorization.`, and `scan-cli-refused.fixture` has 0 lines.
- **CLI table.** Scan with authorization and a repeated port. Run `lcv cli scan-cli-ok -- --range 127.0.0.1/32 --ports $HTTP_PORT,$SLOW_PORT,$CLOSED_PORT,$HTTP_PORT --timeout 300ms --i-am-authorized`. Tier: CLI fixture. Exit `0`. Stdout has the header `IP NAME MAC VENDOR PORTS SHARES` and one row `127.0.0.1 localhost ...` whose `PORTS` cell holds `<HTTP_PORT> open Web` and `<SLOW_PORT> open unknown`, sorted by port number (the fixture ports are random, so either can come first).
- **CLI JSON.** Run the same scan with `--json -`. Run `lcv cli scan-cli-json -- --range 127.0.0.1/32 --ports $HTTP_PORT,$SLOW_PORT,$CLOSED_PORT,$HTTP_PORT --timeout 300ms --json - --i-am-authorized`. Tier: CLI fixture. Exit `0`, stdout is only a JSON array with one host (`"FoundVia": "tcp"`) and exactly three `Ports`, sorted by `Number`: `HTTP_PORT` `open` `Web` with Title `LanCartographer fixture`, `CLOSED_PORT` `closed`, and `SLOW_PORT` `open` `unknown`. Match them by number, not by position.
- **CLI bad ports.** Run `lcv cli scan-cli-bad-port -- --range 127.0.0.1/32 --ports $HTTP_PORT,70000 --i-am-authorized` and `lcv cli scan-cli-empty-port -- --range 127.0.0.1/32 --ports "$HTTP_PORT,," --i-am-authorized`. Tier: CLI fixture. Each exits `2` with empty stdout, 0 fixture lines, and `lancartographer: --ports: invalid port "70000"` or `lancartographer: --ports: invalid port ""`.
- **CLI timeout.** Run `lcv cli scan-cli-timeout0 -- --range 127.0.0.1/32 --ports $HTTP_PORT --timeout 0s --i-am-authorized` and `lcv cli scan-cli-timeoutneg -- --range 127.0.0.1/32 --ports $HTTP_PORT --timeout -1ms --i-am-authorized`. Tier: CLI fixture. Each exits `2` with 0 fixture lines and `lancartographer: --timeout must be greater than zero, got 0s` or `... got -1ms`.
- **CLI concurrency clamp.** Pass a huge budget. Run `lcv cli scan-cli-conc -- --range 127.0.0.1/32 --ports $HTTP_PORT --concurrency 100000 --timeout 300ms --i-am-authorized`. Tier: CLI fixture. Exit `0` and the normal `<HTTP_PORT> open Web` row. `--concurrency 0` also succeeds, because the engine uses the default. This proves only that out-of-range values are accepted; the clamp to 256 (`probe.NewLimiter`) is not observable from outside.
- **CLI bare and extra arguments.** Run `lcv cli scan-cli-bare -- 127.0.0.1/32`, `lcv cli scan-cli-extra -- --range 127.0.0.1/32 --ports $HTTP_PORT --i-am-authorized extra` and `lcv cli scan-cli-dashdash -- --range 127.0.0.1/32 --ports $HTTP_PORT --i-am-authorized -- extra`. Tier: CLI fixture. Each exits `2` with empty stdout, 0 fixture lines, and `lancartographer: unexpected argument "127.0.0.1/32"; use --range CIDR to specify a target` (or `"extra"`).
- **CLI empty range.** Run `lcv cli scan-cli-empty-range -- --range= --ports $HTTP_PORT --i-am-authorized`. Tier: CLI fixture. Exit `2`, 0 fixture lines, and stderr starts `invalid value "" for flag -range: invalid CIDR: netip.ParsePrefix(""): no '/'` followed by the flag usage.
- **CLI unsupported targets.** Run `lcv cli scan-cli-ipv6 -- --range ::1/128 --ports $HTTP_PORT`, `lcv cli scan-cli-mapped -- --range ::ffff:127.0.0.1/128 --ports $HTTP_PORT` and `lcv cli scan-cli-broad-auth -- --range 127.0.0.0/8 --ports $HTTP_PORT --i-am-authorized`. Tier: CLI fixture. Each exits `2` with 0 fixture lines and stderr `lancartographer: scan: ...`, using the same texts as the GUI bullets. None of them mentions `--i-am-authorized`, and adding the flag does not help.
- **CLI omitted range on Linux.** Run `lcv cli scan-cli-norange -- --ports $HTTP_PORT --timeout 200ms`. Tier: CLI fixture. Exit `3`, empty stdout, 0 fixture lines, and `lancartographer: cannot enumerate local interfaces: winutil: AdapterPrefixes is only supported on Windows`.
- **CLI omitted range, no subnets.** Native only (not run here): on a Windows or macOS host with no up physical IPv4 adapter, omitting `--range` exits `3` with `lancartographer: no local interfaces found; pass --range CIDR explicitly`. Do not run this with a network attached, because it would scan the real local subnets.

## Gotchas

- Linux has no adapter enumeration, so the combo stays empty and `--range`-less CLI runs exit 3 with the "cannot enumerate" text. The local-subnet choices, the no-prompt path for a private local `/24`, and the "no local interfaces found" exit are native only. Never prove them by scanning a real LAN.
- The GUI has no timeout or concurrency controls. It always uses 400 ms dial, 800 ms probe and a budget of 128. A full `127.0.0.1/32` scan with `HTTP_PORT,SLOW_PORT` took about 1.8 s here, so `Stop` must land well inside that window. Each `lcv gui click` spends about 0.55 s in its own delays, so the chained `Yes`, `sleep 0.15`, `Stop` line lands `Stop` about 0.85 s after `Yes` (`Stopped · 856ms` and `858ms` measured). Chain the clicks in one shell line, as in the Stop bullet; a shot between them is too slow. Never widen the range to make the scan longer.
- Long status-bar errors widen the main window, and it does not shrink back. The width depends on the rest of the status bar: the `/8` error measured 1454 and 1511 wide, the IPv4-mapped error 1589 and 1645, in two runs. After that, the centered dialogs shift right by half the extra width: `Confirm scan target` `No`/`Yes` sit at about `606 + (W-1280)/2` and `673 + (W-1280)/2` on row 484 (measured 762/826 at W=1589 and 789/856 at W=1645). Read W from `lcv gui windows` and confirm in a shot. The right toolbar buttons and `Default ports` are off screen. Run these bullets last, or start a new run. `::1/128` keeps 1280.
- `Escape` does not close `Confirm scan target`. Click `No`.
- While a scan runs, the progress bar pushes the table down by about 40 px, so the first row is near `230 206`. `230 167` is the first row only after the scan ends and the bar hides.
- `TLS8443_PORT` is the fixed port 8443, and every liveness sweep dials 8443. Another run's scan therefore shows up as a `tls8443` connect in this run's fixture log, and also in `<label>.fixture`. During one decline in this session, another run's `Yes` landed in the same second. Exclude `tls8443` when you prove that nothing was sent.
- The status error does not clear when you edit a field or click `Default ports`. Only the next `Scan` clears it.
- Shares cannot be exercised on loopback, so the count stays `0 shares`. The `Name` column reads `localhost` from reverse DNS on this container. Another host may show `—`.
- A stopped scan's name stays `—`, because Stop skips enrichment. Do not treat that as a naming bug.
- #95 phase 2 (native Windows 10 full matrix plus Windows 11 smoke) gates the first `v*` tag. Every rendered GUI (Linux/Xvfb) pass here is not native acceptance.
- #89: macOS 27 can withhold ARP cache entries, so native scans of real hosts may show a blank MAC and vendor. Finding 8 (the timing of the macOS SMB no-prompt behavior) is not provable from the repo.
- #102 moves inventory store ownership on the UI thread. Re-run Live fill, Stop and Invalid ports after it lands.
- PR #124 bumps Fyne 2.8.3 to 2.8.4. Re-measure every coordinate above after it merges.
- The open suggestion about macOS share listing (`smbutil` run via PATH without an output cap) touches the share count during native scans only.
