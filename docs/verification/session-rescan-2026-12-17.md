# Prepare a rescan · 2026-12-17

Native macOS 27.2.1 (26B131), Apple Silicon, Go 1.27.5 and Apple clang 21.0.0.
Source `2a8965f` and ad-hoc signed bundle executable SHA-256
`0673521666907c7e1614e79a71fdd42be9db5dbccf3740cb86f8e6154d4fafaf`.

## Local checks

Passed from the repository root with the pinned Go toolchain on PATH.

```sh
bash build/build.sh && shasum -a 256 dist/LanCartographer.app/Contents/MacOS/LanCartographer && python3 build/macos-smoke.py dist
go test ./internal/session ./internal/gui -run '^(TestRescanWarnings|TestPrepareRescanOnlyFillsInputs|TestSessionsSelectionPreviewAndSnapshotOwnership)$' -count=1
gofmt -l . && go vet ./... && GOTOOLCHAIN=$(go env GOVERSION) CGO_ENABLED=1 go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
```

Both packaged entry points passed refusal, authorized loopback, HTTP title and JSON checks.
Computer Use drove the packaged app with disposable APPDATA and an owned
loopback fixture (`python3 -I .agents/skills/verify-lancartographer/scripts/fixture.py --dir "$tmp/fx"`).

On main at 13481a4, saved a completed 127.0.0.1/32 scan with two ports.
On the candidate, Prepare rescan was disabled without Before. A synthetic
older version produced a warning. Canceled, opened the matching baseline,
then filled both fields. The fixture event count stayed at five through
preparation and a refused Scan. Explicit approval brought it to nine,
including the HTTP request. The new scan and baseline compared with zero
differences after entering the same context. Checked previews in light and
dark themes. Focused tests cover a scan queued while the preview is open.

[Before](session-rescan/before-light.jpg) · [Preview](session-rescan/prepare-light.jpg) · [Version mismatch](session-rescan/mismatch-light.jpg) · [Prepared fields](session-rescan/filled-light.jpg) · [Authorization](session-rescan/gate-dark.jpg) · [Dark preview](session-rescan/prepare-dark.jpg) · [Comparison](session-rescan/compare-dark.jpg)

No native Windows, Intel Mac, minimum-OS runtime or downloaded release acceptance.
Hosted CI is reported separately on the PR.
