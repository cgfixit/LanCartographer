# Refused hosts and baseline source networks · 2026-12-31

Ubuntu container on linux/amd64, Go 1.27.5, base `cd079d9`. **CLI fixture,
focused tests and rendered GUI under Xvfb, not native acceptance.**

## Refused host, CLI

`127.0.0.2/32` with port 9: every dialed port refuses, and Linux has no ARP or
ICMP fallback.

| Expectation | `main` | Candidate |
| --- | --- | --- |
| `absent: true` | MET, exit 0 | NOT MET (host observed), exit 4 |
| `closed: [9]` | NOT MET, exit 4 | MET, exit 0 |

The candidate records `FoundVia` `tcp-refused` and port 9 `closed`. Without
`--i-am-authorized` it still exits 2 with empty stdout.

The rendered app shows the same result for `127.0.0.1/32` with one closed port:
[light](refused-host-baseline/light.jpg) · [dark](refused-host-baseline/dark.jpg).

## Refusal delay, Windows

Windows retries a refused connection for about two seconds, longer than the
400 ms liveness timeout. `TestTCPDialReportsRefusalWithinTimeout` dials a closed
port on the runner's own LAN address in the hosted `gate` job.

Without the socket option the test failed: the dial timed out after 400 ms. No
other Windows test failed in that run. The option turns the retries off for
liveness timeouts up to two seconds; the hosted result with it is on the PR.

## Baseline source networks

`TestSessionCompareSourceNetworks` runs Compare and the rescan preview on
synthetic interface lists.

| After session | `main` | Candidate |
| --- | --- | --- |
| IPv6 address rotated or gone | Blocked | Compares |
| New IPv4 lease on the same network | Blocked | Compares |
| Other IPv4 network, prefix length or interface | Blocked | Blocked |
| VPN interface joined | Blocked | Blocked |

## Not run

Native Windows and macOS apps, a real routed subnet, and a firewall that
refuses on behalf of unused addresses.
