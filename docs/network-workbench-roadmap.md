# LanCartographer network workbench roadmap

Reviewed 2026-12-27 against `main` at `df710aa`; E4 status updated 2026-12-28.
This is the single long-term
plan. [Issue #95](https://github.com/cgfixit/LanCartographer/issues/95) is the
index for status and owner decisions;
[feature research](research/feature-research-2026-12-27.md) holds the evidence,
sources and fact checks. A roadmap entry is not approval to build or release.

**Direction:** inventory an authorized network, verify what changed, diagnose a
selected service, and share only the evidence the operator chose. The local
computer is another observation point, not a reason to become a general
security suite. The intended flow is see the endpoint → inspect the peer →
verify the service → share selected evidence.

## Status

| Phase | Work | State | Blocked by |
|---|---|---|---|
| 0 | Reconcile the plan, stabilize `main` | Complete 2026-12-18 | — |
| 1 | [macOS diagnostics wave 2](#phase-1-finish-macos-diagnostics-wave-2) | **Next.** `macdiag.Run` hardening shipped in #150 (`cd079d9`); native Apple silicon qualification and the Wi-Fi checklist remain | Native Mac time |
| 2 | [Windows acceptance and first tag](#phase-2-run-native-windows-acceptance-and-decide-the-first-tag) | Not started | Native Windows time |
| 3 | [One-shot CLI service check](#phase-3-add-a-one-shot-cli-service-check) | Gated | Phase 2 evidence and one recorded real use |
| 4 | [Windows Connections](#phase-4-bring-connections-to-windows) | Not started | Neutral row model |
| 5 | [Identity, discovery, bounded observation](#phase-5-admit-identity-discovery-and-bounded-observation-per-task) | Per-item admission | A named operator task for each item |
| 6 | [Context checks and socket diffs](#phase-6-add-network-context-checks-and-manual-socket-diffs) | Proposed | Evidence-envelope decision |
| 7 | [Cross-vantage reconciliation](#phase-7-reconcile-local-listeners-with-other-vantages) | Proposed | Phases 3 and 6 |
| 8 | [External-exposure retests](#phase-8-add-authorized-external-exposure-review) | Proposed | Phase 3 |
| 9 | [Local integrity diffs](#phase-9-add-narrow-local-integrity-diffs) | Proposed | Approved evidence set |
| E | [Enhancements to shipped features](#track-e-enhance-shipped-features) | E4 shipped in #148; the rest proposed | Owner choice |

Phases 5 through 9 are later options. They must not delay the first release.

## What exists today

| Workflow | Supported | Where the observation stops |
|---|---|---|
| Inventory a LAN | GUI or CLI scan of an IPv4 range with bounded TCP discovery, ARP fallback and, on macOS, one ICMP echo | Silent devices can be missed. IPv6 and ranges broader than `/12` are rejected. No continuous monitoring. |
| Inspect a host | Port states, service labels, web titles, certificate expiry, SMB shares, names, MAC, vendor and quick actions | Names can come from cache. macOS 27 can withhold MACs. Vendor lookup covers [16 prefixes](#track-e-enhance-shipped-features). |
| Keep and compare results | Exports, favorites, saved sessions, rescan preparation, categorised comparison, MAC-qualified address moves and redacted evidence | A missing address is not proof of absence. Session JSON is unredacted. |
| Verify expected inventory | CLI `--expect` checks host absence and port states over a completed scan | A timeout does not prove a closed port. |
| Diagnose one service | GUI Check Service: resolve, connect, verified TLS and bounded HTTP for one approved address | One host's observation says nothing about other clients. |
| Inspect this computer | macOS Connections, Route & DNS and Internet Quality with Wi-Fi comparison | Snapshots miss short-lived sockets. A route is not reachability. Windows has none of these. |

## Delivery plan

### Phase 1. Finish macOS diagnostics wave 2

Owner-approved order (#40, 2026-11-16 and 2026-11-20):

1. **Harden `macdiag.Run`** — shipped in #150 (`cd079d9`). With no behavior change: a required positive
   timeout rejected before any subprocess starts, typed missing-binary,
   timeout and non-zero-exit errors that still unwrap to `os.ErrNotExist`,
   `context.DeadlineExceeded` and `*exec.ExitError`, and
   `ValidDiagnosticInterface` moved into `internal/macdiag`. Keep the output
   caps, fixed environment, `WaitDelay` and child reaping. Parent cancellation
   and deadlines still take precedence over the output-limit error. Add a
   bounded line callback only when Path Trace needs it.
2. **Qualify the helpers** on native Apple silicon: exact argv, exit codes,
   timing and redacted output for `ipconfig`, `scutil --proxy`, `networksetup`,
   `socketfilterfw`, `nettop` and `traceroute`. Drop anything that needs
   elevation or cannot be bounded.
3. **Run the shipped Wi-Fi checklist:** Wi-Fi off, disconnected, no gateway, an
   IPv6 gateway, Stop during capture, and whether each state sends a ping.
4. **Addressing & Proxy in Route & DNS:** DHCP, static or self-assigned state,
   proxy, PAC URL (shown, never fetched) and service order. Read-only.
5. **Firewall posture in Connections:** global, block-all and stealth states.
   Mention possible profile enforcement. Never name the firewall as the proven
   cause of a failure.
6. **App Traffic in Connections:** difference two bounded `nettop` samples, join
   on process name and PID, discard decreasing counters, and say that totals
   and sockets are sampled separately. No background poller.
7. **Path Trace as a fifth Tools entry:** resolve once, confirm one numeric
   destination, pass only that literal. Bounded streaming, silent hops labelled
   "no reply", Stop, and child reaping. This is new egress, so `INVARIANTS.md`
   and `SECURITY.md` change in the same PR.
8. **Loaded latency in Internet Quality, if qualified.** Apple documents
   aggregate loaded-latency fields but no jitter field, so
   [skip jitter](research/feature-research-2026-12-27.md#fact-checks) unless
   qualification finds one.

**Exit criterion.** Each tool has a dated record from the packaged app with
synthetic or redacted data, cancellation evidence and stated traffic. User and
security docs match. Windows entries stay hidden. The owner waived the macOS 14
runtime check, so make no minimum-OS runtime claim.

### Phase 2. Run native Windows acceptance and decide the first tag

Gates the first `v*` tag, not every PR. Test one named commit with a disposable
`%APPDATA%` and owned loopback fixtures. Record hashes, OS builds and commands.

- **Windows 10, standard user, full matrix:** launch, authorization refusal and
  approval, inventory, Stop, exports, favorites, sessions, comparison, redacted
  evidence, Check Service, Tools visibility, quick actions and CLI JSON.
- **Windows 11 smoke:** launch, loopback scan, session save/reload, redacted
  preview, one service check and both themes. *Proposed addition:* list shares
  on an owned SMB host, because 24H2 requires SMB signing by default and Pro
  blocks guest fallback.
- **Native Mac:** scan an owned SMB host that requires authentication and
  confirm `smbutil view -N` never prompts (#89 finding 8, fixed in #118).
- **Baselines across versions:** open a synthetic baseline from another app
  version and confirm it compares with a note. #148 was
  [rendered on Linux only](verification/session-version-compat-2026-12-27.md).
- **Tag name:** the app reports `0.1.0`, while `SECURITY.md` starts its support
  policy at v1.0.0. Align them when choosing the tag.

Keep hosted `windows-latest` results separate from native evidence.

**Exit criterion.** Merge `docs/verification/windows-acceptance-YYYY-MM-DD.md`
with a result or a written owner deferral per item. The owner then decides.

### Phase 3. Add a one-shot CLI service check

**Gate:** native Check Service evidence on both systems and one recorded real
operator use. Reuse `internal/servicecheck`. Agree on semantics first:

- Distinct exit codes for usage, refusal, pass, fail and unknown, without
  changing the inventory CLI contract.
- A pinned numeric address, or failure when a name has several answers.
- The same fail-closed authorization, one dial, existing timeouts, verified
  TLS, no proxy and no redirects.
- Strict, versioned JSON in its own artifact, outside inventory sessions.

**Exit criterion.** A loopback fixture shows success, refusal, timeout, TLS
failure, an HTTP result, cancellation and authorization refusal. GUI and CLI
agree for the same target, with native Windows evidence.

### Phase 4. Bring Connections to Windows

First move `Endpoint`, `Connection` and `Snapshot` out of `macdiag` in a
no-behavior-change PR. The shared view consumes neutral rows; collectors stay
per platform. Then evaluate `GetExtendedTcpTable` and `GetExtendedUdpTable`
with owner PIDs: cap buffer growth and retries, treat process names as best
effort, show UDP as local binds, and stay at `asInvoker`.

**Exit criterion.** Inspect, filter and inventory-link work against owned
Windows fixtures. Process exit during attribution, access denial, cancellation
and missing fields are visible.

### Phase 5. Admit identity, discovery and bounded observation per task

Independent options, not a bundle. Each needs one named operator task.

| Option | Constraint |
|---|---|
| Identity corrections | Reversible links within one network context. Preserve conflicting observations; no cross-site identifiers. |
| Connections refresh and highlighting | Foreground and bounded, only if snapshots and phase 6 diffs fall short. Label PID and socket reuse as ambiguous. |
| DNS-SD browsing | A small approved type set, starting with printers and SMB. Bound time, records and TXT. An advertisement never authorizes a probe. |
| IPv6 inventory | Define authorization, zones and artifact semantics first. Start from selected or discovered addresses, never `/64` enumeration. |
| Foreground service watch | One approved service, bounded time, conservative interval, Stop. No daemon. |
| Nmap XML import | A bounded parser that never probes or fetches external XML, and never presents old results as fresh. |

**Exit criterion.** Native permission and cancellation behavior is recorded,
and the evidence cannot be mistaken for a complete network view.

### Phase 6. Add network-context checks and manual socket diffs

- **Context compatibility.** Answer "were these observations taken from the
  same operating context?" using an operator label, platform, interfaces, times,
  completion state and any available route, resolver, proxy or VPN evidence.
  Explain differences and leave incompatible conclusions unknown. Equal private
  subnets at different sites never merge.
- **Socket diff.** Save two explicit Connections snapshots and compare
  listeners, binds, peers and owners. Label PID reuse and restarts as ambiguous.

Saving, opening and comparing send no traffic. Redacted export is separate.

**Exit criterion.** Synthetic fixtures cover the same context, a site change,
VPN and resolver changes, incomplete captures, duplicate rows, missing process
identity and a loopback-only listener, with native macOS UI evidence.

### Phase 7. Reconcile local listeners with other vantages

For "it works on this machine but fails from a LAN client, VPN or container".
Combine a local listener, an inventory observation and service-check artifacts
imported from other operator-controlled machines. No remote agent.

- A loopback-only listener explains why local success proves nothing about the LAN.
- A wildcard listener plus a failed remote check is a discrepancy, not proof of
  a firewall. Different DNS answers suggest checking split DNS, nothing more.
- Without a positive control, the conclusion is unknown. Unmeasured container
  or VM paths stay untested. There is no single health score.

**Exit criterion.** Fixtures reproduce both bind types, remote success and
refusal, differing DNS, stale artifacts and a missing control. Every conclusion
names its evidence and untested paths.

### Phase 8. Add authorized external-exposure review

For "on a domain I may assess, what was observable, what changed, and did the
fix work?" Start with import, not discovery:

- Accept a strict scope file and an exported BIND zone file. No Cloudflare token.
  Importing never resolves or probes. Third-party and CNAME targets stay
  unapproved until included explicitly.
- Keep unsupported records visible as unverified. Show AAAA without probing it.
- Retests confirm concrete endpoints and reuse `servicecheck` in a small bounded
  run. No name brute force, port sweeps, crawling or scoring.
- Label a proxied Cloudflare record as an observation of the edge, not the origin.

**Exit criterion.** Fixtures cover duplicates, malformed and unsupported
records, scope boundaries, proxied metadata, oversized input and cancellation.
Declining the active step sends nothing.

### Phase 9. Add narrow local integrity diffs

For "which approved startup or network settings changed since my baseline?"
This is manual, and it is not malware detection. A first spike covers
user-writable launch agents, selected shell startup files and existing network
diagnostics.

Record only path, size, mode, time, SHA-256 and selected plist fields. Open
regular files without following links, cap everything, and mark unreadable or
mid-capture changes as unknown. "Changed" never becomes "malicious". No
reputation lookup, remediation or continuous monitoring.

**Exit criterion.** Disposable directories cover preserved timestamps,
additions, removals, unreadable files, symlinks, malformed plists and every cap.
Nothing runs after the window closes.

## Track E. Enhance shipped features

Small, independent slices proposed on 2026-12-27. E4 shipped in #148; no other
item is approved. Reasoning
and sources are in the
[research record](research/feature-research-2026-12-27.md#candidates).

| # | Enhancement | Why | Main risk |
|---|---|---|---|
| E1 | **Embed the full IEEE vendor registry** (recommended first) | `internal/oui/data.csv` has 16 prefixes, so most vendors are blank | Binary size; confirm redistribution terms |
| E2 | **Explain macOS Local Network denial and withheld MACs** | A denied scan can look like an empty network, and macOS 27 can hide MACs without an error | Apple offers no simple permission query; wording must stay tentative |
| E3 | **Scale certificate warnings to lifetime** | Fixed 14- and 30-day windows will flag healthy 45-day certificates | Needs `NotBefore`, which is a schema and probe-profile change for sessions |
| E4 | **Compare sessions across app versions** when the probe profile matches. **Shipped in #148.** | Any version bump invalidated every baseline | A test forces a decision on the `inventory-vN` marker when probe code changes, but does not cover `internal/scan/engine.go` |
| E5 | **Label private (randomized) MACs** in the vendor column | Explains a blank that no registry can fill | None significant; ship with E1 |
| E6 | **Sign releases** with Developer ID and Artifact Signing | Smoother first launch and stable macOS permission tracking | Cost, identity checks and CI secrets, which need owner approval |

## Evidence design

Keep inventory sessions stable and add separate, versioned artifacts for other
evidence (recommended, not approved). Each kind owns its payload, strict
decoder, limits, comparison and redaction. A small shared envelope carries the
schema, kind, app version, context, start and finish times, and completion state.

The alternative, growing the session file, ties unrelated privacy rules to one
schema with 8 MiB and 65,536-host limits and no migration path. Do not build a
plugin framework or graph database for this.

## Cross-phase dependencies

| Change | Check before calling it done |
|---|---|
| Phase 1 runner | Every existing caller keeps its limits. Deadlines exist before new helpers are added. |
| Phase 1 Path Trace | Security docs, user docs and the egress justification land together. |
| Phase 2 tag | Old-session behavior is in the release notes. Intel support has an [end date](#pending-owner-decisions). |
| Phase 3 JSON | Address selection, completion and exit codes are frozen before phases 7 and 8 import them. |
| Phase 4 row model | No `lsof` fields or Windows table types reach the GUI. |
| Phase 5 IPv6 and DNS-SD | Policy changes before code. Names and TXT stay untrusted. |
| Phase 6 context | Stays small and kind-neutral. Nothing is retrofitted into session schema 1. |
| Phases 7 and 8 imports | Provenance is visible, selection is explicit, private addresses never auto-merge. |
| E1, E3, E4 | Saved-session comparison still explains every mismatch. |

## Pending owner decisions

| Decision | Recommendation |
|---|---|
| Phase order above | Adopt it, with phases 5 to 9 outside the first-release gate. |
| Separate observation artifacts | Approve before any new evidence schema. |
| Track E order | E1 with E5, then E2. |
| Intel macOS builds | Announce an end date before GitHub retires the Intel runner in fall 2027. |
| Phase 3 gate | Record one real operator use of Check Service. |
| Audit-plan PR shape (#90 D1) | Keep one concern per PR. |
| macOS ARP and SMB evidence (#90 D7) | Settle through the phase 2 SMB check. |
| Native macOS neighbor reader (#90 D9) | Drop it. Two tests place the macOS 27 block at the routing socket it would read. |
| Phase 5, 6, 8 and 9 scope | Decide per item. This list is not blanket approval. |

**Decided 2026-12-27:** saved baselines survive releases. A different app version
adds a note; only a different probe profile blocks comparison (E4, #148).

## Boundaries for every phase

Scan only networks you own or have explicit authorization to inventory. Unauthorized access or scanning may violate the Computer Fraud and Abuse Act, 18 U.S.C. § 1030, and similar laws.

[INVARIANTS.md](../INVARIANTS.md) and [AGENTS.md](../AGENTS.md) hold the full
rules. For planning, these matter most:

- Local reads stay separate from traffic. Every active target is visible before
  contact. Imports perform no lookup or request.
- The app owns a fixed allowlist of helpers and arguments, with deadlines, caps
  and reaping. No shell strings, privileged helper, daemon, runtime download or
  telemetry. Both platforms stay unelevated.
- Helper output, names, TXT records and imported files are untrusted input.
- A timeout, silent host, denied read or failed connection is not proof of
  absence, isolation or compromise.
- Verification uses owned or synthetic fixtures and new dated records.

## Deferred or rejected

- Subdomain brute force, Internet-wide scanning, exploitation, scoring.
- EDR, continuous persistence monitoring, or a KnockKnock or BlockBlock clone.
- Packet capture, traffic blocking, remote administration, auto-remediation. A
  viewer for user-supplied capture files is a separate, unapproved proposal.
- Path Trace `Repeat ×5`, nearby Wi-Fi channel counts and timed Wi-Fi sampling.
- Windows diagnostics beyond Connections. Windows Wi-Fi link readings also
  require location consent.
- A native Cloudflare speed client, Ookla, `mach` and in-app installers.
- Cloudflare account integration and stored credentials.
- Cross-site device tracking and identity claims based only on a MAC or IP.
- A plugin framework, graph database, topology or 3D map, cloud accounts, AI chat.

## History

| Closed issue | Outcome |
|---|---|
| [#22](https://github.com/cgfixit/LanCartographer/issues/22), [#40](https://github.com/cgfixit/LanCartographer/issues/40), [#80](https://github.com/cgfixit/LanCartographer/issues/80), [#90](https://github.com/cgfixit/LanCartographer/issues/90) | Consolidated here. Their comments hold the dated owner decisions. |
| [#82](https://github.com/cgfixit/LanCartographer/issues/82), [#83](https://github.com/cgfixit/LanCartographer/issues/83), [#84](https://github.com/cgfixit/LanCartographer/issues/84) | Shipped in #85 (address moves), #94 (expectations) and #86 (certificate expiry). |
| [#89](https://github.com/cgfixit/LanCartographer/issues/89) | All 23 audit findings dispositioned. One native SMB confirmation moved to phase 2. |
| [#102](https://github.com/cgfixit/LanCartographer/issues/102) | Shipped in #103, #104, #105 and #119. |
| [#125](https://github.com/cgfixit/LanCartographer/issues/125), [#140](https://github.com/cgfixit/LanCartographer/issues/140) | Shipped in #145 and #144. |

Rescan preparation (#138) and categorised change review (#139) also shipped. The
longer pre-consolidation text is in Git history at `df710aa`.
