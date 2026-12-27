# Feature research, 2026-12-27

Evidence behind the [roadmap](../network-workbench-roadmap.md). This is a dated
record: add a new one rather than editing it to look current. Code facts were
read at `df710aa`. Nothing here was run on macOS or Windows, and no competitor
application was tested.

**Confidence labels.** *Read* means the primary page or source was opened.
*Search* means a search summary of the page, not the page itself. *Reported*
means a third party said so and nothing primary confirms it.

## Fact checks

| Earlier claim or open question | Finding | Confidence | Effect |
|---|---|---|---|
| Vendor names come from an embedded OUI database | True, but `internal/oui/data.csv` holds 16 prefixes and describes itself as a hand-maintained subset | Read (code) | README corrected; E1 |
| Does Apple's `networkQuality -c` expose jitter or loaded latency? | The man page lists aggregate loaded fields (`lud_*`) and no jitter field or per-probe array. The mirrored page is dated 2020 and says its list is incomplete | Read [1] | Phase 1 item 8 narrowed to loaded latency |
| `nettop` can sample per-process bytes | `-P`, `-L`, `-x` and `-J` are documented. The page says nothing about privileges | Read [2] | Still needs native qualification |
| `smbutil view -N` does not prompt | Documented as "don't prompt for a password" | Read [3] | Phase 2 still confirms it natively |
| macOS 27 hides the ARP cache | Matches this project's [27.2.1 record](../verification/targeted-arp-2026-11-28.md). An independent test found that programs started by an app get `no entry` from `arp -n`, while Terminal resolves the same host. The routing socket withholds the same entries, and granting Local Network access did not always help. The part of Apple's TN3179 we could read does not mention ARP | Reported [4] | No fix is known; E2 should say "withheld", not blank |
| macOS 27 might also break the phase 1 helpers | The same test found `lsof`, `route` and `scutil` unaffected. Only the ARP and `netstat` socket tables are withheld | Reported [4] | Connections and Route & DNS look safe; still qualify natively |
| Local Network permission matters only for DNS-SD | Wrong. TN3179 says outgoing TCP, UDP unicast, multicast and broadcast all need it from macOS 15. Tools run from Terminal or SSH are exempt | Read [5] | E2; User Guide note |
| Windows 10 is a sensible full-matrix target | Mainstream support ended 2025-10-14. Consumer Extended Security Updates run through 2027-10-12 | Read [6] | Still valid, with an end date |
| Windows 11 needs only a short smoke | From 24H2, SMB signing is required by default, and Pro blocks guest fallback. Share listing against older NAS devices may differ | Search [7] | Phase 2 smoke gains an SMB check |
| Intel Mac builds have no end date | macOS 27 requires Apple silicon. GitHub ends x86_64 macOS runners when the macOS 15 image retires in fall 2027 (another project cites August) | Read (GitHub), Search (macOS 27) [8] | New owner decision |
| Windows could gain the Wi-Fi comparison | `WlanQueryInterface` for the current connection returns access denied without location consent | Read [9] | Stays deferred |
| Advanced IP Scanner is Windows-only | Its page lists Windows 7 to 11 and mentions no macOS build | Read [10] | Positioning holds |

## Candidates

Ranked by user value against effort. Identifiers match the roadmap's Track E.

### Top three

1. **E1. Embed the full IEEE registry (recommended).** Vendor is a headline
   column, and 16 prefixes leave it blank for most devices. A direct run of
   `oui.Lookup` named a `b8:27:eb` Raspberry Pi and returned nothing for the
   newer `dc:a6:32` prefix. IEEE publishes the
   MA-L, MA-M and MA-S lists as CSV [11]. A maintainer would refresh a checked-in
   copy and regenerate it, so runtime stays offline. MA-M and MA-S need
   longest-prefix matching on 28 and 36 bits; today's lookup reads only 24.
   *Downside:* a larger binary and generated diff, both to be measured, and
   redistribution terms that we have not confirmed.
2. **E4. Compare across app versions.** `compareProfiles` in
   `internal/session/compare.go` rejects any `AppVersion` difference even though
   the profile already carries a versioned method string (`inventory-v3…`). The
   first real release would invalidate every saved baseline. A direct run with
   equal profiles and versions `0.1.0` and `0.2.0` was rejected. Block on the
   profile, and show the version difference as a warning.
   *Downside:* correctness then depends on bumping that string whenever probe
   meaning changes, so it needs a focused check. Ship it before the first tag.
3. **E2. Explain Local Network denial.** The app sets
   `NSLocalNetworkUsageDescription` but never tells the user that denial can
   look like an empty network. When a macOS scan finds nothing, or dials fail
   with "no route to host" on a local subnet, point to Privacy & Security →
   Local Network. Forum reports link that error to denial [12].
   Also mark a MAC as unavailable when macOS may be withholding it; a CLI run
   from Terminal may still read it. *Downside:* the same error has other causes,
   so the text must say "may".

### Others

- **E3. Certificate windows.** `certSoon` is 30 days in `internal/model` and
  `expirySoon` is 14 days in `internal/servicecheck`. The CA/Browser Forum is
  cutting maximum lifetimes from 398 to 47 days between March 2026 and March
  2029 [13]. Let's Encrypt moves its default to 64 days on 2027-02-10 and to 45
  days in February 2028, and advises renewing at about two thirds of the
  lifetime [14]. A healthy 45-day certificate renews with 15 days left, so
  inventory would show a countdown for half its normal life. Six-day
  certificates always trigger both. Warn below one third of the lifetime
  instead, with one shared rule. *Downside:* `NotBefore` must be captured, and
  storing it in sessions changes the profile.
- **E5. Randomized MACs.** A locally administered address has no vendor to find.
  `compare.go` already tests for this; the vendor column can say "Private".
- **E6. Signing.** macOS tracks Local Network permission by code signature, and
  Apple recommends an Apple-issued identity [5]. Homebrew's cask rules require
  apps to pass its Gatekeeper checks without a bypass (Read [15]); an ad-hoc,
  un-notarized build would not. On
  Windows, Artifact Signing accepts individual developers in the United States
  and Canada, needs a paid Azure subscription, and does not remove SmartScreen
  prompts at once, because reputation builds with downloads (Read [16]).

### Considered and not proposed

- **A native neighbor-table reader** to restore MACs on macOS 27. This project's
  record and an independent test [4] both place the block at the routing socket,
  which a direct reader would use too. One report names a possible entitlement,
  but nothing primary confirms it.
- **SNMP, SSH banners or credentialed checks.** They widen probing or need
  stored credentials, which conflicts with the invariants.
- **Linux builds.** No operator task has been recorded.

## Comparators

| Tool | What it covers | Implication |
|---|---|---|
| [Advanced IP Scanner](https://www.advanced-ip-scanner.com/) | Portable Windows discovery, shares, CSV, RDP/Radmin, remote power | Discovery is established. Coverage-aware comparison is the difference. |
| [Angry IP Scanner](https://angryip.org/) | Cross-platform scans, pluggable fetchers, several export formats, CLI | Its 3.12.1 release turned MAC and vendor fetchers on by default, which supports E1. |
| [Nmap](https://nmap.org/changelog.html) and Ndiff | Deep scanning and scan comparison; 7.993 is dated 2026-10-23 | Import its XML if a task needs it. Do not recreate it. |
| [TCPView](https://learn.microsoft.com/en-us/sysinternals/downloads/tcpview), CurrPorts, [Netiquette](https://objective-see.org/products/netiquette.html), [Sloth](https://sveinbjorn.org/sloth) | Local socket ownership and changes | Link sockets to inventory rather than compete on columns. |
| [OWASP Amass](https://github.com/owasp-amass/amass) | External asset discovery | Import an approved scope; do not discover. |
| [KnockKnock](https://github.com/Objective-See/KnockKnock), [BlockBlock](https://objective-see.org/products/blockblock.html) | Persistence enumeration and monitoring | Keep phase 9 to a manual diff. BlockBlock needs system privileges and Full Disk Access. |
| [NetBeez](https://netbeez.net/network-monitoring/), [Batfish](https://github.com/batfish/batfish) | Distributed tests and network verification | Multi-vantage checking is not a new idea; claim no first. |

Rows other than the first three carry over from the 2026-11-26 review and were
not rechecked.

## Sources

Checked 2026-12-27.

1. [networkQuality man page](https://keith.github.io/xcode-man-pages/networkQuality.8.html)
2. [nettop man page](https://keith.github.io/xcode-man-pages/nettop.1.html)
3. [smbutil man page](https://keith.github.io/xcode-man-pages/smbutil.1.html)
4. [FrontierStack on macOS 27](https://frontierstack.app/blog/macos-27-hides-netstat-and-arp.html), 2026-09-29, a vendor's own testing; [iwaxx/blog #19](https://github.com/iwaxx/blog/issues/19) (search summary only)
5. [Apple TN3179](https://developer.apple.com/documentation/technotes/tn3179-understanding-local-network-privacy). The operations table and exemptions were read verbatim; the code-signature text came from a page summary.
6. [Windows 10 Extended Security Updates](https://www.microsoft.com/en-us/windows/extended-security-updates)
7. [SMB security hardening](https://learn.microsoft.com/en-us/windows-server/storage/file-server/smb-security-hardening), [third-party NAS with 24H2](https://techcommunity.microsoft.com/blog/filecab/accessing-a-third-party-nas-with-smb-in-windows-11-24h2-may-fail/4154300)
8. [macOS 27 on Intel](https://www.engadget.com/2189939/reminder-macos-27-won-t-work-on-intel-macs/), [GitHub runner notice](https://github.blog/changelog/2025-09-19-github-actions-macos-13-runner-image-is-closing-down/), [WordPress changeset giving August 2027](https://core.trac.wordpress.org/changeset/61237)
9. [Wi-Fi access and location](https://learn.microsoft.com/en-us/windows/win32/nativewifi/wi-fi-access-location-changes)
10. [Advanced IP Scanner](https://www.advanced-ip-scanner.com/)
11. [IEEE Registration Authority](https://standards.ieee.org/develop/regauth/oui/public.html) (search summary only)
12. [Apple forum 776552](https://developer.apple.com/forums/thread/776552), [765285](https://developer.apple.com/forums/thread/765285) (search summary only)
13. [Ballot SC-081v3](https://cabforum.org/2025/04/11/ballot-sc081v3-introduce-schedule-of-reducing-validity-and-data-reuse-periods/)
14. [Let's Encrypt 64-day certificates](https://letsencrypt.org/2026/10/07/64-day-certs), [90 to 45 days](https://letsencrypt.org/2025/12/02/from-90-to-45) (search summary only)
15. [Homebrew Acceptable Casks](https://docs.brew.sh/Acceptable-Casks)
16. [Artifact Signing FAQ](https://learn.microsoft.com/en-us/azure/artifact-signing/faq), [quickstart](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)

Planning sources carried forward from 2026-11-26:
[lsof fields](https://github.com/lsof-org/lsof/blob/master/docs/manpage.md),
[GetExtendedTcpTable](https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedtcptable),
[GetExtendedUdpTable](https://learn.microsoft.com/en-us/windows/win32/api/iphlpapi/nf-iphlpapi-getextendedudptable),
[RFC 7707](https://www.rfc-editor.org/rfc/rfc7707.html) (IPv6 discovery),
[RFC 6763](https://www.rfc-editor.org/rfc/rfc6763.html) (DNS-SD),
[Nmap port states](https://nmap.org/book/man-port-scanning-basics.html),
[Cloudflare zone export](https://developers.cloudflare.com/dns/manage-dns-records/how-to/import-and-export/),
[Endpoint Security](https://developer.apple.com/documentation/endpointsecurity),
[Docker Desktop networking](https://docs.docker.com/desktop/features/networking/).
